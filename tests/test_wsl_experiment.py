from contextlib import redirect_stdout, redirect_stderr
from dataclasses import replace
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import io
import json
from pathlib import Path
import tempfile
import threading
import unittest
from unittest.mock import patch

from nexus import demo
from nexus.__main__ import main
from nexus.config import Settings
from nexus.doctor import diagnose
from nexus.platform import endpoint, filesystem_type, nat_gateway, platform_name, require_linux_paths
from nexus.process import Result
from nexus.provider import LocalProvider, ProviderError
from nexus.sandbox import Sandbox
from nexus.store import Store


ROUTE = "eth0 00000000 010F1A73 0003 0 0 0 00000000"
PRIVATE_ROUTE = ROUTE.replace("010F1A73", "010F1AAC")


class WslTests(unittest.TestCase):
    def test_platform_detection_distinguishes_wsl1_wsl2_and_linux(self):
        for kernel, expected in (
            ("6.6.87.2-microsoft-standard-WSL2", "wsl2"),
            ("5.4.72-microsoft-standard", "wsl2"),
            ("4.4.0-19041-Microsoft", "wsl1"),
            ("6.18.57", "linux"),
        ):
            self.assertEqual(platform_name(kernel), expected)

    def test_nat_gateway_must_be_one_private_ethernet_default(self):
        self.assertEqual(nat_gateway(PRIVATE_ROUTE), "172.26.15.1")
        for routes in (ROUTE, "", PRIVATE_ROUTE.replace("eth0", "wg0"),
                       PRIVATE_ROUTE + "\n" + PRIVATE_ROUTE.replace("010F1AAC", "020F1AAC"),
                       PRIVATE_ROUTE.replace("0003", "0001")):
            with self.subTest(routes=routes), self.assertRaises(ValueError):
                nat_gateway(routes)

    def test_only_active_wsl_nat_can_replace_the_loopback_address(self):
        base = "http://127.0.0.1:8080/v1"
        with patch("nexus.platform.platform_name", return_value="linux"):
            with self.assertRaisesRegex(ValueError, "requires a WSL2 kernel"):
                endpoint(base, "wsl2-nat")
        with patch("nexus.platform.platform_name", return_value="wsl2"), patch(
            "nexus.platform.Path.read_text", return_value=PRIVATE_ROUTE
        ), patch("nexus.platform.run", return_value=Result(0, "nat\n", 0)) as run:
            self.assertEqual(endpoint(base, "wsl2-nat"), "http://172.26.15.1:8080/v1")
            run.assert_called_once_with(["/usr/bin/wslinfo", "--networking-mode"], env={},
                                        timeout=2, limit=1_000)
            for unsafe in ("http://172.26.15.1:8080/v1", "http://[::1]:8080/v1",
                           "https://127.0.0.1:8080/v1"):
                with self.assertRaises(ValueError):
                    endpoint(unsafe, "wsl2-nat")
        with patch("nexus.platform.platform_name", return_value="wsl2"), patch(
            "nexus.platform.run", return_value=Result(0, "mirrored\n", 0)
        ):
            with self.assertRaisesRegex(ValueError, "active NAT"):
                endpoint(base, "wsl2-nat")
            self.assertEqual(endpoint(base, "loopback"), base)

    def test_windows_drive_mounts_are_rejected_on_wsl2(self):
        mountinfo = (
            "1 0 0:1 / / rw - ext4 root rw\n"
            "2 1 0:2 / /mnt/c rw - 9p C:\\ rw\n"
            "3 2 0:3 / /mnt/c/other\\040disk rw - ext4 native rw\n"
        )
        self.assertEqual(filesystem_type(Path("/mnt/c/other disk/repo"), mountinfo), "ext4")
        with patch("nexus.platform.platform_name", return_value="wsl2"), patch(
            "nexus.platform.Path.read_text", return_value=mountinfo
        ):
            require_linux_paths((Path("/home/user/repo"),))
            with self.assertRaisesRegex(ValueError, "WSL Linux filesystem"):
                require_linux_paths((Path("/mnt/c/repo"),))

    def test_enabled_interop_prevents_sandbox_launch(self):
        from nexus.platform import require_no_windows_interop

        with patch("nexus.platform.platform_name", return_value="wsl2"), patch(
            "nexus.platform.Path.glob", return_value=[Path("WSLInterop")]
        ), patch("nexus.platform.Path.read_text", return_value="enabled\n"):
            with self.assertRaisesRegex(RuntimeError, r"\[interop\] enabled=false"):
                require_no_windows_interop()


class ExperimentTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.directory = Path(temporary.name)

    def cli(self, *args):
        combined = io.StringIO()
        with redirect_stdout(combined), redirect_stderr(combined):
            status = main(args)
        return status, combined.getvalue()

    def test_experiments_initialize_real_provider_and_never_use_simulation(self):
        for fixture in ("availability", "duration"):
            with self.subTest(fixture=fixture):
                project = self.directory / fixture
                status, output = self.cli("experiment", str(project), "--model", "local-4b",
                                          "--base-url", "http://127.0.0.1:1337/v1",
                                          "--provider", "openai-compatible", "--json-mode",
                                          "--fixture", fixture)
                self.assertEqual(status, 0, output)
                config = project / "nexus.toml"
                settings = Settings.load(config)
                self.assertEqual(settings.provider, "openai-compatible")
                self.assertTrue(settings.json_mode)
                self.assertEqual(dict(settings.models)["reviewer"], "local-4b")
                status, output = self.cli("--config", str(config), "experiment-result")
                self.assertEqual(status, 0, output)
                summary = json.loads(output)
                self.assertEqual(summary["experiment"], f"{fixture}-v1")
                self.assertEqual(summary["status"], "queued")
                self.assertEqual(summary["attempts"], 0)
                self.assertIsNone(summary["integration_commit"])
                self.assertEqual(len(summary["checks_sha256"]), 64)
                self.assertEqual(len(summary["task_sha256"]), 64)

    def test_preflight_failure_leaves_attempt_budget_intact(self):
        config = demo.seed(self.directory / "demo")
        settings = Settings.load(config)
        with patch("nexus.__main__.Sandbox.preflight", side_effect=RuntimeError("Preflight failed")):
            status, output = self.cli("--config", str(config), "run", "--once")
        self.assertEqual(status, 1)
        self.assertIn("Preflight failed", output)
        with Store(settings.state, settings.repo) as store:
            self.assertEqual(store.tasks()[0]["attempts"], 0)

    def test_application_fixture_reports_all_baseline_failures_within_budget(self):
        project = self.directory / "catalog"
        status, output = self.cli("experiment", str(project), "--fixture", "catalog-app",
                                  "--model", "local", "--workflow", "repair",
                                  "--context-chars", "20000")
        self.assertEqual(status, 0, output)
        settings = Settings.load(project / "nexus.toml")
        self.assertEqual(settings.context_chars, 20_000)
        result = Sandbox(settings).execute(settings.repo)
        self.assertEqual(result.code, 1)
        self.assertFalse(result.reason)
        self.assertIn("Ran 16 tests; passed=2", result.output)
        for area in ("EndToEndTests", "SnapshotTests", "TransactionTests"):
            self.assertRegex(result.output, rf"ERROR: test_\w+ \(test_catalog\.{area}\.")
        status, output = self.cli("--config", str(project / "nexus.toml"), "experiment-result")
        self.assertEqual(status, 0, output)
        self.assertEqual(set(json.loads(output)["check_files_sha256"]), {"test_catalog.py", "run_catalog.py"})

    def test_doctor_checks_real_http_using_auth_and_structured_json(self):
        received = []

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                content = self.rfile.read(int(self.headers["Content-Length"]))
                received.append((self.headers.get("Authorization"), json.loads(content)))
                body = json.dumps({
                    "choices": [{"message": {"content": '{"ok":true}'}, "finish_reason": "stop"}],
                    "usage": {"prompt_tokens": 20, "completion_tokens": 5, "total_tokens": 25},
                }).encode()
                self.send_response(200)
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, *_):
                pass

        config = demo.seed(self.directory / "demo")
        settings = Settings.load(config)
        with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as server:
            active = threading.Thread(target=server.serve_forever)
            active.start()
            try:
                settings = replace(
                    settings, provider="openai-compatible", json_mode=True, api_key_env="NEXUS_TEST_KEY",
                    base_url=f"http://127.0.0.1:{server.server_port}/v1"
                )
                with patch.dict("os.environ", {"NEXUS_TEST_KEY": "test-key"}, clear=False):
                    results = diagnose(settings)
                    status = results["provider"]["models"]["fixture-v1"]
                    self.assertTrue(results["sandbox"]["ok"])
                    self.assertTrue(status["ok"])
                    self.assertEqual(status["tokens"], 25)
                    self.assertEqual(len(received), 1)
                    self.assertEqual(received[0][0], "Bearer test-key")
                    self.assertEqual(received[0][1]["response_format"], {"type": "json_object"})
                    self.assertEqual(received[0][1]["max_tokens"], 128)
                    self.assertNotIn("test-key", json.dumps(results))
                    LocalProvider(replace(settings, schema_mode=True)).probe("fixture-v1")
                    form = received[1][1]["response_format"]
                    self.assertEqual(form["type"], "json_schema")
                    self.assertEqual(form["json_schema"]["schema"]["required"], ["ok"])
                    self.assertEqual(received[1][1]["max_tokens"], 512)
                with patch.dict("os.environ", {"NEXUS_TEST_KEY": ""}):
                    with self.assertRaisesRegex(ProviderError, "NEXUS_TEST_KEY"):
                        LocalProvider(settings).probe("fixture-v1")
                self.assertEqual(len(received), 2)
            finally:
                server.shutdown()
                active.join()
