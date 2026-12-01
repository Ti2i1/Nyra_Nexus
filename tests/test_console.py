import json
from pathlib import Path
import tempfile
import threading
import time
import unittest
from unittest.mock import patch
from urllib.error import HTTPError
from urllib.request import Request, urlopen

from nexus.console import Console
from nexus.desktop import Desktop, Instance


class ConsoleTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name) / "app"
        with patch("nexus.desktop.discover_models", return_value=[]):
            self.desktop = Desktop(self.root)
        self.addCleanup(self.desktop.close)
        self.server = Console(self.desktop)
        self.addCleanup(self.server.server_close)
        self.thread = threading.Thread(target=self.server.serve_forever)
        self.thread.start()
        self.addCleanup(self.thread.join)
        self.addCleanup(self.server.shutdown)

    def call(self, path, data=None, *, auth=True, **extra):
        headers = {}
        if auth:
            headers["Authorization"] = "Bearer " + self.server.token
        if data is not None:
            data = json.dumps(data).encode()
            headers |= {"Content-Type": "application/json", "Origin": self.server.origin}
        headers |= extra
        with urlopen(Request(self.server.origin + path, data=data, headers=headers), timeout=5) as response:
            return response.status, response.read()

    def payload(self, path, data=None):
        return json.loads(self.call(path, data)[1])

    def test_api_checks_capability_host_and_origin(self):
        self.assertIn(b"Nyra_Nexus", self.call("/", auth=False)[1])
        for code, path, data, params in (
            (401, "/api/overview", None, {"auth": False}),
            (403, "/", None, {"Host": "rebound.invalid"}),
            (403, "/api/demo", {}, {"Origin": "https://unrelated.invalid"}),
        ):
            with self.subTest(path=path, code=code):
                with self.assertRaises(HTTPError) as raised:
                    self.call(path, data, **params)
                self.assertEqual(raised.exception.code, code)
        self.assertEqual(self.payload("/api/overview")["projects"], [])

    def test_new_lab_runs_real_checks_and_pause_preserves_journal(self):
        key = self.payload("/api/demo", {})["id"]
        path = "/api/project/" + key
        self.payload(path + "/start", {})
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline:
            view = self.payload(path)
            if any(task["status"] == "completed" for task in view["tasks"]):
                break
            time.sleep(0.06)
        else:
            self.fail(str(view))
        completed = next(task for task in view["tasks"] if task["status"] == "completed")
        self.assertEqual(completed["attempts"], 2)
        self.assertTrue(any(event["kind"] == "test_failed" for event in view["events"]))
        self.assertTrue(any(event["kind"] == "review_approved" for event in view["events"]))
        diff = self.payload(path + "/diff", {"task": completed["id"]})
        self.assertEqual(diff["commit"], completed["result"])
        self.assertIn("3600", diff["diff"])
        self.payload(path + "/pause", {})
        child = self.desktop.children.workers[key]
        self.assertEqual(child.wait(timeout=10), 0)
        self.assertEqual(self.payload(path)["worker"], "paused")
        self.assertTrue(json.loads((self.root / "projects.json").read_text())[key]["paused"])
        self.payload(path + "/start", {})
        self.payload(path + "/stop", {})
        self.assertEqual(self.desktop.children.workers[key].wait(timeout=10), 0)
        self.assertEqual(self.payload(path)["worker"], "stopped")
        self.assertEqual(self.payload(path)["tasks"][-1]["result"], diff["commit"])

    def test_no_worker_on_native_windows(self):
        with patch("nexus.desktop.sys.platform", "win32"):
            self.assertFalse(self.desktop.worker_supported)
            with self.assertRaisesRegex(ValueError, "require Linux or WSL2"):
                self.desktop.use_project({}, "demo")

    def test_duplicate_data_directory_is_rejected(self):
        with self.assertRaisesRegex(ValueError, "already open"):
            Instance(self.root / "console.lock")

    def test_provider_dispatch_requires_confirmation_and_explicit_configuration(self):
        key = self.payload("/api/demo", {})["id"]
        path = "/api/project/" + key
        packet = self.payload(path + "/prepare", {"task": 1, "question": "How can this behavior be checked?"})
        with self.assertRaises(HTTPError) as raised:
            self.call(path + "/dispatch", {"fingerprint": packet["fingerprint"]})
        # The operation is asynchronous, so refusal is available through the operation result.
        self.assertEqual(raised.exception.code, 400)
