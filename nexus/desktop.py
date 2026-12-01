"""Operator-owned project registry and subprocess lifecycle for the desktop console."""

import json
from contextlib import closing
import os
from pathlib import Path
import secrets
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time

from .config import ROLES, Settings
from .discovery import Telemetry, discover_models, tools
from .launch import module_command


def data_directory():
    if os.name == "nt":
        return Path(os.environ.get("LOCALAPPDATA", Path.home() / "AppData" / "Local")) / "Nyra_Nexus"
    return Path(os.environ.get("XDG_DATA_HOME", Path.home() / ".local" / "share")) / "nyra-nexus"


def atomic_text(path, value, validator=None):
    with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=path.parent, delete=False) as stream:
        candidate = Path(stream.name)
        stream.write(value)
    try:
        if validator:
            validator(candidate)
        candidate.replace(path)
    finally:
        candidate.unlink(missing_ok=True)


class Instance:
    def __init__(self, path):
        self.stream = path.open("a+b")
        try:
            if os.name == "nt":
                import msvcrt
                self.stream.seek(0)
                msvcrt.locking(self.stream.fileno(), msvcrt.LK_NBLCK, 1)
            else:
                import fcntl
                fcntl.flock(self.stream, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except OSError as error:
            self.stream.close()
            raise ValueError("This data directory is already open in another console.") from error

    def close(self):
        self.stream.close()


def text_value(data, key, size=240, *, required=True):
    value = data.get(key, "")
    if (not isinstance(value, str) or "\0" in value or len(value) > size
            or (required and not value.strip())):
        raise ValueError(f"{key} must contain up to {size} characters.")
    return value.strip()


def json_string(value):
    # JSON basic strings are TOML-compatible when encoded with literal Unicode.
    return json.dumps(value, ensure_ascii=False)


def project_toml(data, repo, checks):
    writable = text_value(data, "writable", 450).split(",")
    model = text_value(data, "model", 120)
    url = text_value(data, "base_url", 300)
    provider = data.get("provider", "llama.cpp")
    if provider not in {"llama.cpp", "openai-compatible"}:
        raise ValueError("Choose a supported local provider.")
    connection = data.get("connection", "loopback")
    workflow = data.get("workflow", "classic")
    key_env = text_value(data, "api_key_env", 120, required=False)
    role_overrides = data.get("roles", {})
    if not isinstance(role_overrides, dict) or set(role_overrides) - set(ROLES):
        raise ValueError("Choose valid agent roles.")
    section = [
        "[project]", f"repo = {json_string(str(repo))}", f"checks = {json_string(str(checks))}",
        'state = "state"', f"base_ref = {json_string(text_value(data, 'base_ref'))}",
        f"writable = {json_string([item.strip() for item in writable])}",
        'test_command = ["/usr/bin/python3", "-m", "unittest", "discover", "-v", "-s", "/checks"]',
        "", "[model]", f"provider = {json_string(provider)}", f"base_url = {json_string(url)}",
        f"connection = {json_string(connection)}", f"name = {json_string(model)}",
        f"json_mode = {'true' if data.get('structured') is True else 'false'}",
        f"schema_mode = {'true' if data.get('structured') is True else 'false'}",
    ]
    if key_env:
        section.append(f"api_key_env = {json_string(key_env)}")
    if role_overrides:
        section.extend(["", "[model.roles]", *(
            f"{role} = {json_string(text_value(role_overrides, role, 120))}" for role in role_overrides
        )])
    section.extend(["", "[workflow]", f"mode = {json_string(workflow)}", "", "[limits]"])
    for field in ("attempts", "test_seconds", "memory_mib", "model_seconds", "max_tokens", "context_chars"):
        if field in data:
            if type(data[field]) is not int:
                raise ValueError(f"{field} must be an integer.")
            section.append(f"{field} = {data[field]}")
    interval = data.get("proposal_seconds", 3600)
    if type(interval) is not int:
        raise ValueError("proposal_seconds must be an integer.")
    section.extend(["", "[scheduling]", f"proposal_seconds = {interval}", "", "[supervisor]",
                    f"enabled = {'true' if data.get('supervisor') is True else 'false'}"])
    return "\n".join(section) + "\n"


class Children:
    def __init__(self):
        self.workers = {}
        self.draining = {}

    def live(self, ident):
        child = self.workers.get(ident)
        return child if child and child.poll() is None else None

    def state(self, ident):
        if self.live(ident):
            return self.draining.get(ident, "running")
        child = self.workers.get(ident)
        if child and child.returncode:
            return "failed"
        return {"pausing": "paused", "stopping": "stopped"}.get(self.draining.get(ident), "stopped")

    def start(self, ident, config, log, *, once=False):
        if self.live(ident):
            raise ValueError("Wait until the existing worker has stopped.")
        if log.exists() and log.stat().st_size > 1_000_000:
            log.replace(log.with_suffix(".previous.log"))
        with log.open("ab") as stream:
            stream.write((time.strftime("\n[%Y-%m-%d %H:%M:%S] Worker started\n", time.gmtime())).encode())
            stream.flush()
            self.workers[ident] = subprocess.Popen(
                module_command("nexus.console", "--worker", str(config), *(["--once"] if once else [])),
                stdin=subprocess.PIPE, stdout=stream, stderr=subprocess.STDOUT, start_new_session=True,
            )
        self.draining.pop(ident, None)

    def stop(self, ident, mode):
        if child := self.live(ident):
            child.stdin.close()
        self.draining[ident] = mode

    def close(self):
        for ident in self.workers:
            self.stop(ident, "stopping")
        for child in self.workers.values():
            child.wait()


def tail(path, limit=12000):
    try:
        with path.open("rb") as stream:
            stream.seek(max(0, path.stat().st_size - limit))
            return stream.read(limit).decode("utf-8", errors="replace")
    except FileNotFoundError:
        return ""


def journal(settings):
    database = settings.state / "nexus.sqlite3"
    if not database.exists():
        return {"tasks": [], "events": [], "dependencies": [], "usage": {}}
    with closing(sqlite3.connect(database.resolve().as_uri() + "?mode=ro", uri=True, timeout=1)) as db:
        db.row_factory = sqlite3.Row
        tasks = [dict(row) for row in db.execute(
            "SELECT id,title,description,status,attempts,result,base,candidate,ready_at FROM tasks ORDER BY id DESC LIMIT 100"
        )]
        events = [dict(row) | {"data": json.loads(row["data"])} for row in db.execute(
            "SELECT * FROM events ORDER BY id DESC LIMIT 45"
        )]
        dependencies = [dict(row) for row in db.execute(
            "SELECT task,prerequisite FROM task_dependencies ORDER BY task DESC LIMIT 300"
        )]
        usage = {row["provider"]: dict(row) for row in db.execute("""
            SELECT json_extract(s.data,'$.provider') AS provider, count(*) AS calls,
                   sum(coalesce(json_extract(r.data,'$.accounted_tokens'),json_extract(s.data,'$.tokens'))) AS tokens,
                   sum(coalesce(json_extract(r.data,'$.accounted_micro_usd'),json_extract(s.data,'$.micro_usd'))) AS micro_usd
            FROM events s LEFT JOIN events r ON r.kind='hybrid_result'
            AND json_extract(r.data,'$.fingerprint')=json_extract(s.data,'$.fingerprint')
            WHERE s.kind='hybrid_reserved' AND s.time > ? GROUP BY provider
        """, (time.time() - 86400,))}
        supervisor = db.execute("SELECT at FROM reservations WHERE key='codex-supervisor'").fetchone()
        if supervisor:
            usage["codex"] = {"last": supervisor["at"], "calls": int(supervisor["at"] > time.time() - 86400)}
    return {"tasks": tasks, "events": events, "dependencies": dependencies, "usage": usage}


class LocalServer:
    def __init__(self, directory):
        self.directory = directory
        self.log = directory / "llama-server.log"
        self.config = directory / "llama-server.json"
        self.child = None
        self.profile = json.loads(self.config.read_text()) if self.config.is_file() else {}

    def status(self):
        return {
            "profile": self.profile, "running": self.running(), "log": tail(self.log, 6000),
            "exit_code": self.child.poll() if self.child else None,
        }

    def running(self):
        return self.child is not None and self.child.poll() is None

    def start(self, data):
        if self.running():
            raise ValueError("Stop the owned llama.cpp instance before starting another.")
        if data.get("confirm") is not True:
            raise ValueError("Explicitly confirm launching this installed program and loading the selected model.")
        executable = Path(text_value(data, "executable", 1200)).expanduser().resolve(strict=True)
        weight = Path(text_value(data, "weights", 1200)).expanduser().resolve(strict=True)
        if executable.name.lower() not in {"llama-server", "llama-server.exe"} or not executable.is_file():
            raise ValueError("Choose an installed llama-server executable.")
        if weight.suffix.lower() != ".gguf" or not weight.is_file():
            raise ValueError("Choose an existing GGUF model file.")
        profile = {"executable": str(executable), "weights": str(weight), "alias": text_value(data, "alias", 120)}
        for field, low, high in (("port", 1024, 65535), ("threads", 1, 128),
                                 ("gpu_layers", 0, 999), ("context", 512, 65536)):
            number = data.get(field)
            if type(number) is not int or not low <= number <= high:
                raise ValueError(f"{field} must be an integer between {low} and {high}.")
            profile[field] = number
        argv = [str(executable), "--model", str(weight), "--alias", profile["alias"], "--host", "127.0.0.1",
                "--port", str(profile["port"]), "--threads", str(profile["threads"]), "--ctx-size",
                str(profile["context"]), "--n-gpu-layers", str(profile["gpu_layers"]), "--parallel", "1",
                "--no-webui"]
        if self.log.exists() and self.log.stat().st_size > 1_000_000:
            self.log.replace(self.log.with_suffix(".previous.log"))
        with self.log.open("ab") as stream:
            self.child = subprocess.Popen(
                argv, cwd=executable.parent, stdin=subprocess.DEVNULL, stdout=stream, stderr=subprocess.STDOUT,
                env=child_environment(),
                creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0) if os.name == "nt" else 0,
            )
        self.profile = profile
        atomic_text(self.config, json.dumps(profile, indent=2) + "\n")

    def stop(self):
        if self.running():
            self.child.terminate()
            try:
                self.child.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self.child.kill()
                self.child.wait()


def child_environment():
    inherited = {"PATH", "HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "LANG", "LC_ALL",
                 "SYSTEMROOT", "WINDIR", "TEMP", "TMP", "TMPDIR", "LD_LIBRARY_PATH", "LD_LIBRARY_PATH_ORIG",
                 "CUDA_VISIBLE_DEVICES", "HIP_VISIBLE_DEVICES", "ROCR_VISIBLE_DEVICES"}
    env = {key: value for key, value in os.environ.items() if key.upper() in inherited}
    if getattr(sys, "frozen", False):
        # PyInstaller's bundled libraries must not leak into the separately installed inference server.
        original = env.pop("LD_LIBRARY_PATH_ORIG", None)
        env.pop("LD_LIBRARY_PATH", None)
        if original is not None:
            env["LD_LIBRARY_PATH"] = original
    return env


class Desktop:
    def __init__(self, root):
        self.root = root.resolve()
        self.root.mkdir(parents=True, mode=0o700, exist_ok=True)
        if os.name != "nt" and (self.root.stat().st_uid != os.getuid() or self.root.stat().st_mode & 0o077):
            raise ValueError("Use a private data directory owned by your user (mode 0700).")
        self.instance = Instance(self.root / "console.lock")
        try:
            path = self.root / "projects.json"
            self.projects = json.loads(path.read_text(encoding="utf-8")) if path.is_file() else {}
            self.children = Children()
            self.model_server = LocalServer(self.root)
            self.telemetry = Telemetry()
            self.local_models = discover_models()
            self.tools = tools()
            self.shutdown_requested = False
        except BaseException:
            self.instance.close()
            raise

    @property
    def worker_supported(self):
        return sys.platform == "linux"

    def require_worker(self):
        if not self.worker_supported:
            raise ValueError("The native console is available, but isolated workers require Linux or WSL2.")

    def project_path(self, ident):
        return self.root / "projects" / ident

    def config(self, ident):
        return Path(self.projects[ident]["config"])

    def settings(self, ident):
        self.require_worker()
        return Settings.load(self.config(ident))

    def save(self):
        atomic_text(self.root / "projects.json", json.dumps(self.projects, indent=2) + "\n")

    def use_project(self, data, kind):
        self.require_worker()
        name = "Verified workflow lab" if kind == "demo" else text_value(data, "name", 90)
        ident = secrets.token_hex(6)
        root = self.project_path(ident)
        if kind == "register":
            config = Path(text_value(data, "config", 1200)).expanduser().resolve(strict=True)
            existing = next((key for key, item in self.projects.items() if Path(item["config"]) == config), None)
            if existing:
                return existing
            self.check_repository(config)
            root.mkdir(parents=True, mode=0o700)
        else:
            root.mkdir(parents=True, mode=0o700)
            try:
                if kind == "demo":
                    from . import demo
                    config = demo.seed(root / "lab")
                else:
                    config = root / "nexus.toml"
                    repo = Path(text_value(data, "repo", 1200)).expanduser().resolve(strict=True)
                    checks = Path(text_value(data, "checks", 1200)).expanduser().resolve(strict=True)
                    atomic_text(config, project_toml(data, repo, checks), self.check_repository)
            except BaseException:
                import shutil
                shutil.rmtree(root)
                raise
        self.projects[ident] = {"name": name, "config": str(config), "managed": kind == "create",
                                "demo": kind == "demo", "autostart": False, "paused": False,
                                "policy": str(root / "hybrid.toml")}
        self.save()
        return ident

    @staticmethod
    def check_repository(config):
        from .git import Repository
        settings = Settings.load(config)
        repository = Repository(settings)
        root = repository.git("rev-parse", "--show-toplevel").strip()
        if Path(root).resolve() != settings.repo:
            raise ValueError("Choose the top level of the managed Git repository.")
        repository.git("rev-parse", "--verify", settings.base_ref + "^{commit}")

    def start(self, ident, *, confirm=False, autostart=False):
        settings = self.settings(ident)
        if settings.supervisor and not confirm:
            raise ValueError("This project enables scheduled Codex assistance. Confirm this start explicitly.")
        if any(other != ident and self.children.live(other) for other in self.projects):
            raise ValueError("This console runs one project worker at a time. Pause the active project first.")
        self.children.start(ident, self.config(ident), self.project_path(ident) / "worker.log")
        self.projects[ident]["paused"] = False
        for project in self.projects.values():
            project["autostart"] = False
        self.projects[ident]["autostart"] = bool(autostart and not settings.supervisor)
        self.save()

    def worker_state(self, ident):
        state = self.children.state(ident)
        if self.projects[ident].get("paused") and state == "stopped":
            return "paused"
        return state

    def change_model(self, ident, data):
        if not self.projects[ident]["managed"] or self.children.live(ident):
            raise ValueError("Stop the worker before updating a console-managed configuration.")
        settings = self.settings(ident)
        stable = {
            "writable": ",".join(map(str, settings.writable)), "base_ref": settings.base_ref,
            "model": dict(settings.models)["developer"], "base_url": settings.base_url,
            "provider": settings.provider, "connection": settings.connection, "structured": settings.schema_mode,
            "api_key_env": settings.api_key_env or "",
            "roles": {role: model for role, model in settings.models
                      if role != "developer" and model != dict(settings.models)["developer"]},
            **{field: getattr(settings, field) for field in (
                "attempts", "test_seconds", "memory_mib", "model_seconds", "max_tokens", "context_chars",
                "proposal_seconds", "supervisor", "workflow",
            )}, **data,
        }
        atomic_text(self.config(ident), project_toml(stable, settings.repo, settings.checks), Settings.load)

    def autostart(self):
        for ident, record in self.projects.items():
            if record["autostart"]:
                try:
                    self.start(ident, autostart=True)
                except (OSError, ValueError, RuntimeError) as error:
                    record["autostart_error"] = str(error)

    def stop(self, ident, *, paused):
        self.children.stop(ident, "pausing" if paused else "stopping")
        self.projects[ident]["autostart"] = False
        self.projects[ident]["paused"] = paused
        self.save()

    def project_view(self, ident):
        record = self.projects[ident]
        value = {"id": ident, **record, "worker": self.worker_state(ident)}
        try:
            settings = self.settings(ident)
            value |= journal(settings)
            child = self.children.live(ident)
            value["worker_rss_kib"] = self.telemetry.memory.process(child.pid)[0] if child else None
            value["settings"] = {field: str(getattr(settings, field)) for field in ("repo", "checks", "state")}
            value["settings"] |= {field: getattr(settings, field) for field in (
                "base_ref", "provider", "base_url", "connection", "workflow", "attempts", "test_seconds",
                "memory_mib", "model_seconds", "max_tokens", "context_chars", "proposal_seconds", "supervisor",
                "api_key_env", "schema_mode",
            )}
            value["settings"]["writable"] = list(map(str, settings.writable))
            value["settings"]["models"] = dict(settings.models)
            value["log"] = tail(self.project_path(ident) / "worker.log")
            from .hybrid import policies
            policy = Path(record["policy"])
            routes = policies(policy, settings) if policy.exists() else []
            value["routes"] = [
                {key: item for key, item in vars(route).items() if key != "key_env"}
                | {"credential_ready": bool(os.environ.get(route.key_env))} for route in routes
            ]
        except (OSError, RuntimeError, sqlite3.Error, ValueError, KeyError) as error:
            value["error"] = str(error)
        return value

    def overview(self):
        return {
            "hardware": self.telemetry.read(), "tools": self.tools, "local_models": self.local_models,
            "worker_supported": self.worker_supported, "data_dir": str(self.root),
            "owned_model": self.model_server.status(),
            "projects": [{"id": ident, "name": item["name"], "worker": self.worker_state(ident)}
                         for ident, item in self.projects.items()],
            "external_credentials": {name: bool(os.environ.get(variable)) for name, variable in (
                ("Claude", "NEXUS_ANTHROPIC_API_KEY"), ("Gemini", "NEXUS_GEMINI_API_KEY")
            )},
        }

    def save_route(self, ident, data):
        from .hybrid import policies
        settings = self.settings(ident)
        provider = data.get("provider")
        if provider not in {"claude", "gemini"}:
            raise ValueError("Select Claude or Gemini.")
        path = Path(self.projects[ident]["policy"])
        import tomllib
        old = tomllib.loads(path.read_text()) if path.exists() else {}
        options = {
            "enabled": data.get("enabled") is True,
            "model": text_value(data, "model", 100),
            "key_env": {"claude": "NEXUS_ANTHROPIC_API_KEY", "gemini": "NEXUS_GEMINI_API_KEY"}[provider],
        }
        for field in ("priority", "daily_calls", "daily_tokens", "daily_micro_usd", "max_output",
                      "input_usd_per_million", "output_usd_per_million"):
            if type(data.get(field)) not in (int, float):
                raise ValueError(f"{field} must be a number.")
            options[field] = data[field]
        if options["enabled"] and data.get("confirm") is not True:
            raise ValueError("Confirm the operator budget before enabling the route.")
        old.setdefault("routes", {})[provider] = options
        content = "\n".join(f"[routes.{route}]\n" + "\n".join(
            f"{key} = {json_string(value)}" for key, value in values.items()
        ) for route, values in old["routes"].items())
        atomic_text(path, content + "\n", lambda candidate: policies(candidate, settings))

    def action(self, ident, kind, data):
        settings = self.settings(ident)
        if kind == "start":
            self.start(ident, confirm=data.get("confirm") is True, autostart=data.get("autostart") is True)
            return {}
        if kind in {"pause", "stop"}:
            self.stop(ident, paused=kind == "pause")
            return {}
        if kind == "edit":
            self.change_model(ident, data)
            return {}
        if kind == "route":
            self.save_route(ident, data)
            return {}
        if kind == "doctor":
            from .doctor import diagnose
            return diagnose(settings, not (data.get("probe_model") is True))
        from .store import Store
        with Store(settings.state, settings.repo) as store:
            if kind == "task":
                after = data.get("after", [])
                if not isinstance(after, list) or any(type(value) is not int for value in after):
                    raise ValueError("Prerequisites must be numeric task IDs.")
                result = store.submit(text_value(data, "title", 150), text_value(data, "goal", 4000), after=after)
                if result is None:
                    raise ValueError("This task title already exists.")
                return {"id": result}
            if kind == "approve":
                store.approve(data["task"])
                return {}
            if kind == "diff":
                from .git import Repository
                task = next((item for item in store.tasks() if item["id"] == data.get("task")), None)
                if not task:
                    raise ValueError("Unknown task.")
                candidate = task["result"] or task["candidate"]
                base = task["base"]
                if not candidate:
                    events = store.history(task=task["id"], kinds=("candidate",), limit=1)
                    if events:
                        candidate = events[0]["data"].get("commit")
                        base = events[0]["data"].get("base", base)
                if not base or not candidate:
                    raise ValueError("This task has no candidate diff.")
                return {"diff": Repository(settings).diff(base, candidate, limit=32000), "commit": candidate}
            if kind == "lesson":
                from .memory import lessons
                return lessons(store, text_value(data, "query", required=False), limit=20)
            if kind == "decision":
                store.event("hybrid_decision", text_value(data, "note", 2000))
                return {}
            from .hybrid import dispatch, existing, handoff, packet, policies
            if kind == "prepare":
                return packet(store, data["task"], text_value(data, "question", 1500),
                              share_task=data.get("share_task") is True, share_memory=data.get("share_memory") is True)
            if kind == "dispatch" and data.get("confirm") is True:
                policy = Path(self.projects[ident]["policy"])
                routes = policies(policy, settings) if policy.exists() else []
                provider = data.get("provider")
                if provider:
                    routes = [route for route in routes if route.provider == provider]
                return dispatch(store, text_value(data, "fingerprint", 64), routes)
            if kind == "handoff":
                return handoff(store, text_value(data, "fingerprint", 64), data["task"])
            if kind == "propose":
                result = existing(store, text_value(data, "fingerprint", 64), "hybrid_result")
                if not result or not result["data"]["answer"]:
                    raise ValueError("No recorded provider reply for that fingerprint.")
                return {"proposals": [store.submit(item["title"], item["description"], proposed=True)
                                      for item in result["data"]["answer"]["tasks"]]}
        raise ValueError("Unknown operation or missing explicit approval.")

    def close(self):
        try:
            self.children.close()
            self.model_server.stop()
        finally:
            self.instance.close()


def managed_worker(config, once=False):
    if sys.platform != "linux":
        raise RuntimeError("The development worker requires Linux or WSL2.")
    from .__main__ import worker
    from .store import Store
    stopping = threading.Event()

    def lease():
        os.read(sys.stdin.fileno(), 1)
        stopping.set()

    threading.Thread(target=lease, daemon=True).start()
    settings = Settings.load(config)
    with Store(settings.state, settings.repo) as store:
        worker(settings, store, once=once, stopping=stopping)
