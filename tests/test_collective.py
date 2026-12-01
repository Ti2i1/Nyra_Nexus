from argparse import Namespace
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from nexus.collective import changed_files, plan_steps, run
from nexus.experiment import FIXTURES
from nexus.provider import Completion


class CollectiveTests(unittest.TestCase):
    def test_planner_cannot_escape_known_targets_or_create_cycles(self):
        targets = {"a", "b"}
        a = {"target": "a", "goal": "Finish a", "after": []}
        b = {"target": "b", "goal": "Finish b", "after": ["a"]}
        self.assertEqual(plan_steps({"steps": [b, a]}, targets), [b, a])
        with self.assertRaisesRegex(ValueError, "cycle"):
            plan_steps({"steps": [a | {"after": ["b"]}, b]}, targets)
        with self.assertRaisesRegex(ValueError, "target"):
            plan_steps({"steps": [a, b | {"target": "settings.py"}]}, targets)

    def test_body_edits_preserve_signatures_and_reject_out_of_scope_targets(self):
        fixture = FIXTURES["catalog-app"].directory
        files = {path.relative_to(fixture).as_posix(): path.read_text()
                 for path in (fixture / "src").rglob("*.py")}
        response = [{"target": "Catalog.apply", "body": "return 3"}]
        path, = changed_files(files, response, {"Catalog.apply"})
        self.assertIn("def apply(self, assets, *, replace=False, dry_run=False):", path["content"])
        self.assertEqual(path["content"].count("return 3"), 1)
        self.assertTrue(path["content"].endswith("return asset.key, asset.label, asset.site, asset.quantity\n"))
        with self.assertRaisesRegex(ValueError, "outside"):
            changed_files(files, response, {"read_snapshot"})
        with self.assertRaisesRegex(ValueError, "nested definition"):
            changed_files(files, [{"target": "Catalog.apply",
                                   "body": "def apply(self, assets):\n    return 3"}], {"Catalog.apply"})

    def test_resume_charges_interrupted_call_and_rejects_regression(self):
        def proposal(body):
            return Completion({"summary": "Change snapshot reader", "changes": [
                {"target": "read_snapshot", "body": body},
            ]}, "fixture", 0.1, 100, 30, 70)

        with tempfile.TemporaryDirectory() as root:
            args = Namespace(directory=Path(root) / "trial", mode="solo", model="fixture",
                             base_url="http://127.0.0.1:8080/v1", calls=3, budget=6400,
                             max_tokens=1400, model_seconds=240, resume=False)
            with patch("nexus.collective.LocalProvider.complete", side_effect=[
                proposal('data = json.load(stream)\nreturn [Asset(**row) for row in data["assets"]]'),
                KeyboardInterrupt(),
            ]):
                with self.assertRaises(KeyboardInterrupt):
                    run(args)
            args.resume = True
            with patch("nexus.collective.LocalProvider.complete",
                       return_value=proposal("raise NotImplementedError")) as model:
                result = run(args)

        self.assertEqual(result["status"], "failed")
        self.assertIsNone(result["release"])
        self.assertEqual(model.call_count, 1)
        self.assertEqual(result["calls_used"], 3)
        self.assertEqual(result["charged_completion_tokens"], 1540)
        checkpoints = [e for e in result["events"] if e["kind"] == "collective_checkpoint"]
        regression, = [e for e in result["events"] if e["kind"] == "collective_regression"]
        self.assertEqual(len(checkpoints), 1)
        self.assertIn("test_catalog.SnapshotTests.test_read_valid_and_empty", regression["data"]["lost"])

    def test_unchanged_completed_request_stops_before_consuming_more_calls(self):
        response = Completion({"summary": "No edit", "changes": []}, "fixture", 0.1, 100, 30, 70)
        with tempfile.TemporaryDirectory() as root:
            args = Namespace(directory=Path(root) / "trial", mode="solo", model="fixture",
                             base_url="http://127.0.0.1:8080/v1", calls=6, budget=6400,
                             max_tokens=1400, model_seconds=240, resume=False)
            with patch("nexus.collective.LocalProvider.complete", return_value=response) as model:
                report = run(args)
        self.assertEqual(model.call_count, 2)
        self.assertEqual(report["calls_used"], 2)
        self.assertTrue(any(event["kind"] == "collective_stalled" for event in report["events"]))
