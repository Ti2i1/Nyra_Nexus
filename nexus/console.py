"""Loopback-only desktop console. The browser never receives provider credentials."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
from pathlib import Path
import re
import secrets
import signal
import sqlite3
import sys
import time
import webbrowser

from .desktop import Desktop, data_directory, managed_worker, text_value
from .discovery import discover_models, models


WEB = Path(__file__).with_name("web")
ASSETS = {
    "/": ("index.html", "text/html; charset=utf-8"),
    "/app.js": ("app.js", "text/javascript; charset=utf-8"),
    "/app.css": ("app.css", "text/css; charset=utf-8"),
    "/mark.svg": ("mark.svg", "image/svg+xml"),
}
PROJECT = re.compile(r"/api/project/([a-f0-9]{12})(?:/([a-z]+))?\Z")
OPERATION = re.compile(r"/api/operation/([a-f0-9]{16})\Z")
errors = (OSError, ValueError, RuntimeError, sqlite3.Error, KeyError, TypeError)


class Console(HTTPServer):
    def __init__(self, desktop, port=0):
        super().__init__(("127.0.0.1", port), Handler)
        self.desktop = desktop
        self.authority = f"127.0.0.1:{self.server_port}"
        self.origin = f"http://{self.authority}"
        self.token = secrets.token_urlsafe(32)
        self.runner = ThreadPoolExecutor(max_workers=1, thread_name_prefix="console-operation")
        self.operations = {}

    def get_request(self):
        client, address = super().get_request()
        client.settimeout(4)
        return client, address

    def begin(self, callback, *args):
        if any(not future.done() for future in self.operations.values()):
            raise ValueError("Wait for the current operation to finish.")
        if len(self.operations) >= 16:
            self.operations.pop(next(iter(self.operations)))
        ident = secrets.token_hex(8)
        self.operations[ident] = self.runner.submit(callback, *args)
        return {"operation": ident}

    def operation(self, ident):
        future = self.operations[ident]
        if not future.done():
            return {"done": False}
        try:
            return {"done": True, "value": future.result()}
        except errors as error:
            return {"done": True, "error": str(error)}

    def server_close(self):
        super().server_close()
        self.runner.shutdown(wait=True)


class Handler(BaseHTTPRequestHandler):
    server_version = "Nyra_Nexus"

    def log_message(self, fmt, *args):
        # The capability is printed only once by the launcher.
        pass

    def deliver(self, code, payload, kind="application/json; charset=utf-8"):
        self.send_response(code)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(payload)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("X-Frame-Options", "DENY")
        self.send_header("Content-Security-Policy",
                         "default-src 'none'; script-src 'self'; style-src 'self'; "
                         "img-src 'self'; connect-src 'self'; form-action 'none'; frame-ancestors 'none'")
        self.end_headers()
        self.wfile.write(payload)

    def json(self, code, value):
        self.deliver(code, json.dumps(value, ensure_ascii=False).encode("utf-8"))

    def trusted(self, *, write=False, api=True):
        if self.headers.get("Host") != self.server.authority:
            self.json(403, {"error": "Use the exact local address from the launcher."})
            return False
        if not api:
            return True
        header = self.headers.get("Authorization", "").encode()
        if not secrets.compare_digest(header, b"Bearer " + self.server.token.encode()):
            self.json(401, {"error": "Open the session URL emitted by the launcher."})
            return False
        if write and self.headers.get("Origin") != self.server.origin:
            self.json(403, {"error": "This operation must originate from the local console."})
            return False
        return True

    def do_GET(self):
        if not self.trusted(api=self.path not in ASSETS):
            return
        if self.path in ASSETS:
            name, content_type = ASSETS[self.path]
            self.deliver(200, (WEB / name).read_bytes(), content_type)
            return
        try:
            if self.path == "/api/overview":
                value = self.server.desktop.overview()
            elif match := PROJECT.fullmatch(self.path):
                if match[2]:
                    raise KeyError(self.path)
                value = self.server.desktop.project_view(match[1])
            elif match := OPERATION.fullmatch(self.path):
                value = self.server.operation(match[1])
            else:
                raise KeyError(self.path)
            self.json(200, value)
        except KeyError:
            self.json(404, {"error": "Unknown resource."})
        except errors as error:
            self.json(400, {"error": str(error)})

    def request_body(self):
        if self.headers.get_content_type() != "application/json" or self.headers.get("Transfer-Encoding"):
            raise ValueError("Use a bounded JSON request.")
        length = int(self.headers.get("Content-Length", "0"))
        if not 0 < length <= 16384:
            raise ValueError("Invalid request length.")
        value = json.loads(self.rfile.read(length))
        if not isinstance(value, dict):
            raise ValueError("Expected a JSON object.")
        return value

    def do_POST(self):
        if not self.trusted(write=True):
            return
        desktop = self.server.desktop
        try:
            data = self.request_body()
            if desktop.shutdown_requested:
                raise ValueError("The console is draining its workers.")
            if self.path.startswith("/api/project/") and (match := PROJECT.fullmatch(self.path)):
                if not match[2]:
                    raise KeyError(self.path)
                if match[2] == "dispatch" and data.get("confirm") is not True:
                    raise ValueError("Explicit approval of the provider payload is required.")
                if match[2] in {"doctor", "dispatch"}:
                    value = self.server.begin(desktop.action, match[1], match[2], data)
                else:
                    value = desktop.action(match[1], match[2], data)
            elif self.path in {"/api/create", "/api/demo", "/api/register"}:
                value = {"id": desktop.use_project(data, self.path.removeprefix("/api/"))}
            elif self.path == "/api/discover":
                desktop.local_models = discover_models()
                value = {"servers": desktop.local_models}
            elif self.path == "/api/models":
                value = {"models": models(text_value(data, "url", 300))}
            elif self.path == "/api/llama/start":
                desktop.model_server.start(data)
                value = {}
            elif self.path == "/api/llama/stop":
                if any(desktop.children.live(ident) for ident in desktop.children.workers):
                    raise ValueError("Pause the active project before stopping its model server.")
                value = self.server.begin(desktop.model_server.stop)
            elif self.path == "/api/shutdown":
                desktop.shutdown_requested = True
                for ident in desktop.children.workers:
                    desktop.children.stop(ident, "stopping")
                value = {}
            else:
                raise KeyError(self.path)
            self.json(200, value)
        except KeyError:
            self.json(400, {"error": "Unknown operation or missing field."})
        except errors as error:
            self.json(400, {"error": str(error)})


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data-dir", type=Path, default=data_directory())
    parser.add_argument("--port", type=int, default=0, help="loopback port (0 chooses a free port)")
    parser.add_argument("--no-browser", action="store_true")
    parser.add_argument("--worker", type=Path, help=argparse.SUPPRESS)
    parser.add_argument("--once", action="store_true", help=argparse.SUPPRESS)
    args = parser.parse_args(argv)
    try:
        if args.worker:
            managed_worker(args.worker, once=args.once)
            return 0
        desktop = Desktop(args.data_dir)
        try:
            with Console(desktop, args.port) as application:
                url = application.origin + "/#" + application.token
                print(f"Nyra_Nexus is available at {url}", flush=True)
                previous = signal.signal(signal.SIGTERM, lambda *_: setattr(desktop, "shutdown_requested", True))
                try:
                    if not args.no_browser:
                        webbrowser.open(url)
                    desktop.autostart()
                    application.timeout = 0.4
                    while True:
                        if desktop.shutdown_requested and not any(
                            desktop.children.live(ident) for ident in desktop.children.workers
                        ):
                            break
                        application.handle_request()
                        if desktop.shutdown_requested:
                            for ident in desktop.children.workers:
                                desktop.children.stop(ident, "stopping")
                finally:
                    signal.signal(signal.SIGTERM, previous)
        finally:
            desktop.close()
    except KeyboardInterrupt:
        return 0
    except errors as error:
        print(f"Nyra_Nexus: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
