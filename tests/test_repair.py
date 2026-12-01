from contextlib import redirect_stdout
import io
from pathlib import Path
import tempfile
import unittest

from nexus.__main__ import main
from nexus.config import Settings
from nexus.engine import Engine
from nexus.provider import Completion
from nexus.repair import apply_edits
from nexus.store import Store


SOURCE = "src/duration.py"


class ScopedEdits(unittest.TestCase):
    def test_orders_edits_and_preserves_untouched_content(self):
        base = {SOURCE: "keep me\r\nfrom old import item\r\nother\r\n"}
        edits = [
            {"path": SOURCE, "old": "from old import item", "new": "from new import item"},
            {"path": SOURCE, "old": "keep me", "new": "keep me"},
            {"path": SOURCE, "old": "import item", "new": "import updated"},
        ]
        self.assertEqual(apply_edits(base, base, edits, base), [
            {"path": SOURCE, "content": "keep me\r\nfrom new import updated\r\nother\r\n"},
        ])
        self.assertIn("from old", base[SOURCE])
        self.assertEqual(apply_edits(base, base, [edits[1]], base), [])
        self.assertEqual(apply_edits(base, {SOURCE: base[SOURCE] + "changes"}, [edits[1]], base), [])

    def test_rejects_stale_ambiguous_and_unsupplied_anchors(self):
        base = {SOURCE: "aaa", "src/other.py": "keep"}
        for path, old in ((SOURCE, "aa"), (SOURCE, "old"), ("src/other.py", "keep"),
                          ("../nexus.toml", "aaa")):
            with self.subTest(path=path, old=old), self.assertRaises(ValueError):
                apply_edits(base, base, [{"path": path, "old": old, "new": "b"}], {SOURCE})


class RepairIntegration(unittest.TestCase):
    def test_repair_uses_baseline_and_resumes_candidate_then_reviews(self):
        class Provider:
            calls = []

            def complete(self, model, role, instruction, context):
                self.calls.append((role, context))
                if role == "reviewer":
                    reply = {"decision": "approve", "summary": "Change matches the tested contract"}
                else:
                    if context["task"]["attempts"] == 1:
                        old, new = "not digits.isdigit()", "not digits.isascii() or not digits.isdigit()"
                    else:
                        old, new = "not digits.isascii()", "digits.startswith('0') or not digits.isascii()"
                    reply = {"summary": "Repair validation", "edits": [{"path": SOURCE, "old": old, "new": new}]}
                return Completion(reply, model, 0, None)

        with tempfile.TemporaryDirectory() as temporary, redirect_stdout(io.StringIO()):
            target = Path(temporary) / "fixture"
            self.assertEqual(main(["experiment", str(target), "--fixture", "duration-repair",
                                   "--model", "local", "--workflow", "repair"]), 0)
            settings = Settings.load(target / "nexus.toml")
            provider = Provider()
            with Store(settings.state, settings.repo) as store:
                engine = Engine(settings, store, provider=provider)
                engine.start()
                baseline_sha = engine.repository.head()
                self.assertTrue(engine.step())
                self.assertEqual(store.tasks()[0]["status"], "queued")
                with store.db:
                    store.db.execute("UPDATE tasks SET ready_at=0")
            with Store(settings.state, settings.repo) as store:
                engine = Engine(settings, store, provider=provider)
                engine.start()
                self.assertTrue(engine.step())
                self.assertEqual(store.tasks()[0]["status"], "completed")
                self.assertEqual(len(store.history(kinds=("baseline_failed",))), 1)
                self.assertEqual(len(store.history(kinds=("test_failed",))), 1)
                self.assertEqual(len(store.history(kinds=("review_approved",))), 1)
                parent = engine.repository.head()
                dependent = store.submit("Already fixed", "Check existing tests.", after=[1])
                self.assertTrue(engine.step())
                self.assertEqual(store.tasks()[1]["id"], dependent)
                self.assertEqual(store.tasks()[1]["status"], "failed")
                self.assertEqual(engine.repository.head(), parent)
                store.submit("Missing predecessor", "Must wait for the integrated version.", after=[1])
                engine.repository.git("update-ref", "refs/nexus/integration", baseline_sha, parent)
                self.assertTrue(engine.step())
                self.assertEqual(store.tasks()[2]["status"], "blocked")
        self.assertEqual([role for role, _ in provider.calls], ["developer", "developer", "reviewer"])
        first, retry = [context for role, context in provider.calls if role == "developer"]
        self.assertIn("FAIL:", first["baseline_failure"])
        self.assertIn("not digits.isascii()", retry["files"][SOURCE])
        self.assertTrue(retry["recent_feedback"])


class PrerequisiteTests(unittest.TestCase):
    def test_later_task_waits_and_failure_blocks_transitively(self):
        with tempfile.TemporaryDirectory() as temporary:
            state = Path(temporary) / "state"
            with Store(state, "/repo") as store:
                first = store.submit("first", "Goal")
                second = store.submit("second", "Goal", after=[first])
                third = store.submit("third", "Goal", after=[second])
                self.assertEqual(store.tasks()[2]["after"], [second])
                active = store.claim("base", 3)
                self.assertEqual(active["id"], first)
                self.assertIsNone(store.claim("base", 3))
                store.finish(active, "failed", "Failed test")
            with Store(state, "/repo") as store:
                self.assertIsNone(store.claim("base", 3))
                self.assertEqual([t["status"] for t in store.tasks()], ["failed", "blocked", "blocked"])
                self.assertEqual({e["task"] for e in store.history(kinds=("blocked",))}, {second, third})

    def test_rejects_unapproved_and_unknown_prerequisites(self):
        with tempfile.TemporaryDirectory() as temporary:
            with Store(Path(temporary) / "state", "/repo") as store:
                proposal = store.submit("proposal", "Goal", proposed=True)
                for ident in (proposal, 900, 2**63):
                    with self.assertRaises(ValueError):
                        store.submit("dependent", "Goal", after=[ident])
                store.approve(proposal)
                child = store.submit("dependent", "Goal", after=[proposal])
                self.assertEqual(store.tasks()[1]["id"], child)
