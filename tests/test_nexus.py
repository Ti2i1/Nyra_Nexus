from dataclasses import replace
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import tempfile
import threading
import unittest
from unittest.mock import patch

from nexus import demo
from nexus.config import Settings, local_url
from nexus.engine import Engine, compact_failure
from nexus.git import GitError, INTEGRATION
from nexus.process import Result
from nexus.provider import Completion, LocalProvider, ProviderError, SimulatedProvider
from nexus.sandbox import Sandbox
from nexus.store import Store
from nexus.supervisor import scheduled_review


class ProjectCase(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name) / "project"
        self.config = demo.seed(self.root)
        self.settings = Settings.load(self.config)

    def store(self):
        return Store(self.settings.state, self.settings.repo)

    def ready(self, store):
        with store.db:
            store.db.execute("UPDATE tasks SET ready_at=0")

    def initialize_with_failed_attempt(self, store):
        engine = Engine(self.settings, store)
        engine.start()
        self.assertTrue(engine.step())
        self.assertEqual(store.tasks()[0]["status"], "queued")
        self.assertEqual(len(store.history(kinds=("test_failed",))), 1)
        self.ready(store)
        return engine


class WorkflowTests(ProjectCase):
    def test_repairs_real_code_and_integration_is_independent_of_main(self):
        with self.store() as store, store.worker_lock():
            first = self.initialize_with_failed_attempt(store)
            base = first.repository.head()
            self.assertIn("FAIL: test_hours", store.history(kinds=("test_failed",))[0]["detail"])
        with self.store() as store, store.worker_lock():
            second = Engine(self.settings, store)
            second.start()
            with patch.object(second.provider, "complete", wraps=second.provider.complete) as complete:
                self.assertTrue(second.step())
            developer_context = next(call.args[3] for call in complete.call_args_list
                                     if call.args[1] == "developer")
            self.assertIn('"h": 60', developer_context["previous_candidate_diff"])
            self.assertIn("FAIL: test_hours", developer_context["task_history"][0]["detail"])
            second.propose()
            demo.verify(self.settings, store)
            self.assertEqual(second.repository.git("rev-parse", "main").strip(), base)
            self.assertIn("3600", second.repository.git("show", f"{INTEGRATION}:src/duration.py"))
            self.assertIn("NotImplementedError", (self.settings.repo / "src/duration.py").read_text())
            self.assertEqual(list(second.repository.worktrees.iterdir()), [])
            self.assertEqual(len(store.history(kinds=("review_approved",))), 1)
            store.approve(2)
            self.assertEqual(store.tasks()[1]["status"], "queued")
            self.assertIsNone(store.submit("  DOKUMENTIERE Fehlermeldungen für ungültige Dauern ",
                                           "duplicate", proposed=True))

    def test_restart_after_journal_before_git_promotion(self):
        with self.store() as store:
            engine = self.initialize_with_failed_attempt(store)
            with patch.object(engine, "_integrate", side_effect=KeyboardInterrupt):
                with self.assertRaises(KeyboardInterrupt):
                    engine.step()
            prepared = store.unfinished()[0]
            self.assertEqual(prepared["status"], "prepared")
            self.assertNotEqual(engine.repository.head(), prepared["candidate"])
        with self.store() as store:
            recovery = Engine(self.settings, store)
            recovery.start()
            self.assertEqual(recovery.repository.head(), prepared["candidate"])
            self.assertEqual(store.tasks()[0]["status"], "completed")
            self.assertEqual(list(recovery.repository.worktrees.iterdir()), [])

    def test_restart_after_git_promotion_does_not_repeat_it(self):
        with self.store() as store:
            engine = self.initialize_with_failed_attempt(store)
            with patch.object(store, "finish", side_effect=KeyboardInterrupt):
                with self.assertRaises(KeyboardInterrupt):
                    engine.step()
            sha = engine.repository.head()
            self.assertEqual(store.unfinished()[0]["candidate"], sha)
        with self.store() as store:
            recovery = Engine(self.settings, store)
            with patch.object(recovery.repository, "promote") as promote:
                recovery.start()
            promote.assert_not_called()
            self.assertEqual(store.tasks()[0]["result"], sha)
            self.assertEqual(len(store.history(kinds=("completed",))), 1)

    def test_stale_review_cannot_overwrite_human_ref_update(self):
        with self.store() as store:
            engine = self.initialize_with_failed_attempt(store)
            with patch.object(engine, "_integrate", side_effect=KeyboardInterrupt):
                with self.assertRaises(KeyboardInterrupt):
                    engine.step()
            repository = engine.repository
            base = repository.head()
            tree = repository.git("rev-parse", f"{base}^{{tree}}").strip()
            manual = repository.git("commit-tree", tree, "-p", base, "-m", "Operator change").strip()
            repository.git("update-ref", INTEGRATION, manual, base)
        with self.store() as store:
            recovery = Engine(self.settings, store)
            recovery.start()
            self.assertEqual(recovery.repository.head(), manual)
            self.assertEqual(store.tasks()[0]["status"], "queued")
            self.assertIn("changed since review", store.history(kinds=("rejected",))[0]["detail"])
            self.ready(store)
            self.assertTrue(recovery.step())
            self.assertEqual(recovery.repository.git("rev-parse", f"{INTEGRATION}^").strip(), manual)

    def test_interrupted_attempt_consumes_budget_and_never_promotes(self):
        with self.store() as store:
            settings = replace(self.settings, attempts=1)
            engine = Engine(settings, store)
            engine.start()
            base = engine.repository.head()
            with patch.object(engine, "_attempt", side_effect=KeyboardInterrupt):
                with self.assertRaises(KeyboardInterrupt):
                    engine.step()
        with self.store() as store:
            recovery = Engine(settings, store)
            recovery.start()
            self.assertEqual(recovery.repository.head(), base)
            self.assertEqual(store.tasks()[0]["status"], "failed")
            self.assertEqual(len(store.history(kinds=("interrupted",))), 1)
            self.assertFalse(recovery.step())

    def test_restart_cleans_partial_worktree_creation(self):
        with self.store() as store:
            engine = Engine(self.settings, store)
            engine.start()
            task = store.claim(engine.repository.head(), 3)
            path = engine.repository.checkout_path(task)
            path.mkdir(parents=True)
            (path / "partial").touch()
        with self.store() as store:
            recovery = Engine(self.settings, store)
            recovery.start()
            self.assertFalse(path.exists())
            self.assertEqual(store.tasks()[0]["status"], "queued")

    def test_review_request_changes_prevents_integration(self):
        class DemandingReview(SimulatedProvider):
            def complete(self, model, role, instruction, context):
                if role == "reviewer":
                    return Completion({"decision": "changes", "summary": "Clarify the contract."},
                                      model, 0, None)
                return super().complete(model, role, instruction, context)

        with self.store() as store:
            first = self.initialize_with_failed_attempt(store)
            base = first.repository.head()
            second = Engine(replace(self.settings, attempts=2), store, provider=DemandingReview())
            self.assertTrue(second.step())
            self.assertEqual(second.repository.head(), base)
            self.assertEqual(store.tasks()[0]["status"], "failed")
            self.assertEqual(len(store.history(kinds=("test_passed",))), 1)
            self.assertEqual(len(store.history(kinds=("review_changes",))), 1)

    def test_only_one_worker_may_hold_the_project_lock(self):
        with self.store() as first, self.store() as second, first.worker_lock():
            with self.assertRaisesRegex(RuntimeError, "already owns"):
                with second.worker_lock():
                    self.fail("Second worker acquired the lock")

    def test_rejects_protected_paths_and_symlink_parents(self):
        with self.store() as store:
            engine = Engine(self.settings, store)
            engine.start()
            task = store.claim(engine.repository.head(), 3)
            checkout = engine.repository.checkout(task)
            (checkout / "src/ref").symlink_to(self.root, target_is_directory=True)
            for path in ("../nexus.toml", "src/../../nexus.toml", ".git/config", "outside",
                         "src/.hidden", "src/ref/nexus.toml"):
                with self.subTest(path=path):
                    with self.assertRaises(ValueError):
                        engine.repository.candidate(checkout, task, [{"path": path, "content": "bad"}])
            self.assertEqual(self.config.read_text(), demo.TOML)

    def test_git_external_filters_rejected(self):
        with self.store() as store:
            engine = Engine(self.settings, store)
            engine.repository.git("config", "filter.external.clean", "cat")
            with self.assertRaisesRegex(GitError, "filters"):
                engine.start()

    def test_sandbox_blocks_writes_network_processes_and_host_files(self):
        source = self.root / "isolated"
        source.mkdir()
        (source / "candidate.txt").write_text("candidate")
        self.assertTrue(self.config.is_file())
        script = """
import os
from pathlib import Path
import socket

assert Path('/project/candidate.txt').read_text() == 'candidate'
assert not Path(HOST_FILE).exists()
assert 'NEXUS_TEST_SECRET' not in os.environ
Path('/tmp/can-write').write_text('ok')
for action in (lambda: Path('/project/candidate.txt').write_text('bad'),
               lambda: Path('/checks/can-write').touch(),
               socket.socket, os.fork):
    try:
        action()
    except OSError:
        pass
    else:
        raise AssertionError('sandbox operation succeeded')
"""
        settings = replace(self.settings, test_command=(
            "/usr/bin/python3", "-c", f"HOST_FILE = {str(self.config)!r}\n" + script,
        ))
        with patch.dict("os.environ", {"NEXUS_TEST_SECRET": "hidden"}):
            result = Sandbox(settings).execute(source)
        self.assertEqual((result.code, result.reason), (0, ""), result.output)
        self.assertEqual((source / "candidate.txt").read_text(), "candidate")

    def test_time_and_output_limits_fail_closed(self):
        root = self.settings.repo
        settings = replace(self.settings, test_seconds=1, test_command=(
            "/usr/bin/python3", "-c", "import time; time.sleep(20)",
        ))
        slow = Sandbox(settings).execute(root)
        self.assertEqual(slow.reason, "Zeitlimit")
        settings = replace(settings, test_seconds=3, test_command=(
            "/usr/bin/python3", "-c", "print('x' * 40_000)",
        ))
        noisy = Sandbox(settings).execute(root)
        self.assertEqual(noisy.reason, "Ausgabelimit")
        self.assertEqual(len(noisy.output), 24_000)

    def test_test_process_obeys_address_space_limit(self):
        settings = replace(self.settings, memory_mib=96, test_command=(
            "/usr/bin/python3", "-c", "bytearray(128 * 1024**2)",
        ))
        result = Sandbox(settings).execute(self.settings.repo)
        self.assertNotEqual(result.code, 0)
        self.assertIn("MemoryError", result.output)

    def test_supervisor_default_off_and_daily_reservation_survives_reopen(self):
        with self.store() as store:
            engine = Engine(self.settings, store)
            engine.start()
            task = store.claim(engine.repository.head(), 3)
            store.finish(task, "failed", "Example outcome")
            with patch("nexus.supervisor.run") as call:
                scheduled_review(self.settings, store)
                call.assert_not_called()
            enabled = replace(self.settings, supervisor=True)
            with patch("nexus.supervisor.shutil.which", return_value="/usr/bin/codex"), patch(
                "nexus.supervisor.run", return_value=Result(0, "Review notes", 1.0)
            ) as call:
                scheduled_review(enabled, store)
                call.assert_called_once()
                self.assertIn("read-only", call.call_args.args[0])
                self.assertIn(b"Example outcome", call.call_args.kwargs["data"])
        with self.store() as store, patch("nexus.supervisor.run") as call:
            scheduled_review(enabled, store)
            call.assert_not_called()
            self.assertEqual(len(store.history(kinds=("supervisor",))), 1)

    def test_long_test_output_preserves_multiple_failed_test_cases(self):
        divider = "\n" + "=" * 70 + "\n"
        detail = divider.join((
            "test output\n" * 100,
            "ERROR: test_zero_length\n    self.assertEqual(merge_busy([(1, 1)]), [])\nValueError: reversed\n",
            "FAIL: test_touching\n    self.assertEqual(merge_busy([(1, 3), (3, 5)]), [(1, 5)])"
            "\nAssertionError: got two intervals\n" + "more output\n" * 100,
        ))
        compact = compact_failure(detail)
        self.assertIn("ERROR: test_zero_length", compact)
        self.assertIn("ValueError: reversed", compact)
        self.assertIn("FAIL: test_touching", compact)
        self.assertIn("AssertionError: got two intervals", compact)
        self.assertLessEqual(len(compact), 1_800)


class ProviderTests(ProjectCase):
    def test_endpoint_rejects_external_hosts_and_auth_in_url(self):
        for url in ("https://api.openai.com/v1", "http://192.168.1.1/v1",
                    "http://attacker@localhost/v1", "file:///tmp", "http://localhost/v1?q=1"):
            with self.subTest(url=url), self.assertRaises(ValueError):
                local_url(url)
        self.assertEqual(local_url("http://localhost:9000/v1/"), "http://127.0.0.1:9000/v1")
        self.assertEqual(local_url("http://[::1]:9000/v1"), "http://[::1]:9000/v1")

    def test_openai_protocol_role_model_usage_and_no_redirects(self):
        received = []

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                received.append((self.path, json.loads(self.rfile.read(int(self.headers["Content-Length"])))))
                if self.path.startswith("/redirect/"):
                    self.send_response(302)
                    self.send_header("Location", "/unintended")
                    self.end_headers()
                    return
                body = json.dumps({
                    "choices": [{"message": {"content": '{"plan":"concrete"}'}}],
                    "usage": {"total_tokens": 42},
                }).encode()
                self.send_response(200)
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, *_):
                pass

        with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as server:
            active = threading.Thread(target=server.serve_forever)
            active.start()
            try:
                base = f"http://127.0.0.1:{server.server_port}"
                settings = replace(self.settings, base_url=base + "/v1", provider="openai-compatible")
                with patch.dict("os.environ", {"HTTP_PROXY": "http://127.0.0.1:1", "NO_PROXY": ""}):
                    completion = LocalProvider(settings).complete("assigned-model", "planner", "Plan", {})
                self.assertEqual(completion.data, {"plan": "concrete"})
                self.assertEqual(completion.tokens, 42)
                self.assertEqual(received[0][0], "/v1/chat/completions")
                self.assertEqual(received[0][1]["model"], "assigned-model")
                redirect = LocalProvider(replace(settings, base_url=base + "/redirect/v1"))
                with self.assertRaisesRegex(ProviderError, "302"):
                    redirect.complete("assigned-model", "planner", "Plan", {})
                self.assertEqual([path for path, _ in received],
                                 ["/v1/chat/completions", "/redirect/v1/chat/completions"])
            finally:
                server.shutdown()
                active.join()


if __name__ == "__main__":
    unittest.main()
