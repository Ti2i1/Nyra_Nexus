from argparse import Namespace
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from nexus import experiment, frontier
from nexus.config import Settings
from nexus.hybrid import Route, apply_patch, dispatch, handoff, learn, packet
from nexus.memory import for_task, lessons
from nexus.store import Store


def route(provider, priority=1):
    return Route(provider, "model", "NEXUS_TEST_KEY", 1, 15000, 30000, 1, 3, 500, priority)


class HybridTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        args = Namespace(directory=Path(temporary.name) / "project", fixture="duration-repair",
                         model="fixture", provider="simulated", base_url="http://127.0.0.1:8080/v1",
                         connection="loopback", api_key_env=None, json_mode=False, schema_mode=False,
                         attempts=2, model_seconds=120, max_tokens=1024, context_chars=14000, workflow="classic")
        self.settings = Settings.load(experiment.seed(args))
        self.store = Store(self.settings.state, self.settings.repo)
        self.addCleanup(self.store.db.close)

    def test_exact_packet_cannot_dispatch_twice_and_rate_limit_has_no_fallback(self):
        ticket = packet(self.store, 1, "How should zero duration be handled?")
        self.assertNotIn("parse_duration", ticket["prompt"])
        with patch.dict("os.environ", {"NEXUS_TEST_KEY": "test-key"}):
            with patch("nexus.hybrid.api_call", side_effect=AssertionError("unexpected network")):
                calls = []
                def limited(selected, prompt):
                    calls.append((selected.provider, prompt))
                    return {"error": "HTTP 429", "status": 429, "retry_seconds": 60}
                value = dispatch(self.store, ticket["fingerprint"], [route("claude"), route("gemini")], call=limited)
                self.assertEqual(value["provider"], "claude")
                self.assertEqual(calls, [("claude", ticket["prompt"])])
                with self.assertRaisesRegex(ValueError, "reservation"):
                    dispatch(self.store, ticket["fingerprint"], [route("gemini")], call=limited)
                new = packet(self.store, 1, "Different question")
                with self.assertRaisesRegex(ValueError, "No eligible"):
                    dispatch(self.store, new["fingerprint"], [route("claude")], call=limited)
        self.assertEqual(len(calls), 1)

    def test_mock_frontier_patch_runs_sandbox_and_becomes_retrievable_knowledge(self):
        ticket = packet(self.store, 1, "Provide a strict duration parser")
        sha = ticket["fingerprint"]
        content = (
            'import re\n\ndef parse_duration(value):\n'
            '    match = re.fullmatch(r"([1-9][0-9]{0,8})([smh])", value)\n'
            '    if not match:\n        raise ValueError("invalid duration")\n'
            '    return int(match[1]) * {"s": 1, "m": 60, "h": 3600}[match[2]]\n'
        )
        with patch.dict("os.environ", {"NEXUS_TEST_KEY": "test-key"}):
            dispatch(self.store, sha, [route("gemini")], call=lambda *_: {
                "answer": {"advice": "Use ASCII digits and reject leading zero.", "tasks": [],
                           "files": [{"path": "src/duration.py", "content": content}]},
                "input_tokens": 130, "output_tokens": 190,
            })
        handoff(self.store, sha, 1)
        self.assertEqual(lessons(self.store, "duration"), [])
        self.assertIn("unverified_external_advice", for_task(self.store, self.store.tasks()[0]))
        release = apply_patch(self.settings, self.store, sha, 1, "duration-repair")
        verified = learn(self.settings, self.store, sha, 1, "duration-repair",
                         "Use an ASCII regular expression with fullmatch.", "duration parser")
        self.assertTrue(verified["passed"])
        self.assertEqual(lessons(self.store, "duration")[0]["commit"], release["release"])
        self.assertEqual(lessons(self.store, "sqlite"), [])

    def test_official_request_shapes_and_provider_usage(self):
        claude = frontier.request("claude", "my-model", "key", "prompt", 500)
        gemini = frontier.request("gemini", "my-model", "key", "prompt", 500)
        self.assertEqual(claude.full_url, "https://api.anthropic.com/v1/messages")
        self.assertEqual(json.loads(claude.data)["max_tokens"], 500)
        self.assertEqual(gemini.full_url,
                         "https://generativelanguage.googleapis.com/v1beta/models/my-model:generateContent")
        self.assertEqual(gemini.get_header("X-goog-api-key"), "key")
        gemini_reply = {
            "candidates": [{"finishReason": "STOP", "content": {"parts": [{"text": "{}"}]}}],
            "usageMetadata": {"promptTokenCount": 12, "candidatesTokenCount": 7, "thoughtsTokenCount": 8},
        }
        claude_reply = {"stop_reason": "end_turn", "content": [{"type": "text", "text": "{}"}],
                        "usage": {"input_tokens": 5, "cache_read_input_tokens": 7, "output_tokens": 15}}
        for name, response in (("gemini", gemini_reply), ("claude", claude_reply)):
            self.assertEqual(frontier.completion(name, response),
                             {"answer": {}, "input_tokens": 12, "output_tokens": 15})
