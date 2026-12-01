"""Operator-owned settings. No model response is interpreted as configuration."""

from dataclasses import dataclass
import ipaddress
from pathlib import Path, PurePosixPath
import re
import tomllib
from urllib.parse import urlsplit

from .platform import require_linux_paths


ROLES = ("planner", "developer", "reviewer", "proposer")
WORKFLOWS = ("classic", "repair")
COMPONENT = re.compile(r"[A-Za-z0-9_][A-Za-z0-9_.-]*\Z")


def relative_path(value):
    if not isinstance(value, str) or len(value) > 180:
        raise ValueError("Invalid relative file path")
    path = PurePosixPath(value)
    if not path.parts or path.as_posix() != value or any(
        not COMPONENT.fullmatch(part) for part in path.parts
    ):
        raise ValueError(f"Invalid relative file path: {value!r}")
    return path


def local_url(value):
    if not isinstance(value, str) or any(c.isspace() or ord(c) < 32 for c in value):
        raise ValueError("Invalid model base URL")
    url = urlsplit(value)
    if (url.scheme not in ("http", "https") or not url.hostname
            or url.username is not None or url.password is not None
            or url.query or url.fragment):
        raise ValueError("Model base URL must be a loopback HTTP(S) URL")
    host = "127.0.0.1" if url.hostname == "localhost" else url.hostname
    try:
        address = ipaddress.ip_address(host)
    except ValueError as exc:
        raise ValueError("Use localhost or a loopback IP for model inference") from exc
    if not address.is_loopback:
        raise ValueError("Model inference is restricted to loopback")
    authority = f"[{address}]" if address.version == 6 else str(address)
    if url.port is not None:
        authority += f":{url.port}"
    return f"{url.scheme}://{authority}{url.path.rstrip('/')}"


def integer(section, name, default, minimum, maximum):
    value = section.get(name, default)
    if type(value) is not int or not minimum <= value <= maximum:
        raise ValueError(f"{name} must be an integer between {minimum} and {maximum}")
    return value


def overlaps(first, second):
    return first.is_relative_to(second) or second.is_relative_to(first)


@dataclass(frozen=True)
class Settings:
    repo: Path
    state: Path
    checks: Path
    base_ref: str
    writable: tuple[PurePosixPath, ...]
    test_command: tuple[str, ...]
    attempts: int
    test_seconds: int
    memory_mib: int
    poll_seconds: int
    proposal_seconds: int
    provider: str
    base_url: str
    models: tuple[tuple[str, str], ...]
    model_seconds: int
    max_tokens: int
    context_chars: int
    supervisor: bool
    connection: str = "loopback"
    api_key_env: str | None = None
    json_mode: bool = False
    workflow: str = "classic"
    schema_mode: bool = False

    @classmethod
    def load(cls, config_path):
        config_path = Path(config_path).resolve()
        with config_path.open("rb") as stream:
            data = tomllib.load(stream)
        project = data["project"]
        model = data.get("model", {})
        limits = data.get("limits", {})
        scheduling = data.get("scheduling", {})
        repo, state, checks = [
            (config_path.parent / project[key]).resolve()
            for key in ("repo", "state", "checks")
        ]
        require_linux_paths((repo, state, checks, config_path, Path(__file__).resolve()))
        if not repo.is_dir() or not checks.is_dir():
            raise ValueError("Project repository and trusted checks directory must exist")
        installation = Path(__file__).resolve().parent
        protected = (checks, state, installation)
        if any(overlaps(repo, path) for path in protected) or any(
            overlaps(first, second)
            for index, first in enumerate(protected)
            for second in protected[index + 1:]
        ) or config_path.is_relative_to(repo) or config_path.is_relative_to(checks):
            raise ValueError("Project, state, trusted checks and Nexus code must be disjoint")
        for path in protected[:2]:
            if path.is_relative_to("/usr") or path.is_relative_to("/lib"):
                raise ValueError("State and checks must be outside the sandbox runtime mounts")
        writable = project.get("writable", [])
        if not isinstance(writable, list) or not writable:
            raise ValueError("Configure at least one writable project path")
        command = project.get("test_command", [])
        if (not isinstance(command, list) or not command
                or any(not isinstance(arg, str) or "\0" in arg for arg in command)
                or not re.fullmatch(r"/usr/bin/[A-Za-z0-9_.+-]+", command[0])):
            raise ValueError("test_command must be an argv list using an absolute /usr/bin program")
        base_ref = project.get("base_ref", "HEAD")
        if not isinstance(base_ref, str) or not base_ref or base_ref.startswith("-"):
            raise ValueError("Invalid base_ref")
        kind = model.get("provider", "llama.cpp")
        if kind not in ("llama.cpp", "openai-compatible", "simulated"):
            raise ValueError("Unknown provider")
        base_url = local_url(model.get("base_url", "http://127.0.0.1:8080/v1"))
        connection = model.get("connection", "loopback")
        if connection not in ("loopback", "wsl2-nat"):
            raise ValueError("model.connection must be loopback or wsl2-nat")
        if connection == "wsl2-nat" and (urlsplit(base_url).hostname != "127.0.0.1"
                                         or urlsplit(base_url).scheme != "http"):
            raise ValueError("wsl2-nat needs an http://127.0.0.1 base URL as a port/path template")
        api_key_env = model.get("api_key_env")
        if api_key_env is not None and (not isinstance(api_key_env, str)
                                        or not re.fullmatch(r"NEXUS_[A-Z0-9_]+", api_key_env)):
            raise ValueError("model.api_key_env must name a NEXUS_* environment variable")
        json_mode = model.get("json_mode", False)
        if type(json_mode) is not bool:
            raise ValueError("model.json_mode must be a boolean")
        schema_mode = model.get("schema_mode", False)
        if type(schema_mode) is not bool or (schema_mode and not json_mode):
            raise ValueError("model.schema_mode must be a boolean and requires model.json_mode")
        role_models = model.get("roles", {})
        if set(role_models) - set(ROLES):
            raise ValueError("Unknown model role")
        models = tuple((role, role_models.get(role, model.get("name", "nexus-local")))
                       for role in ROLES)
        if any(not isinstance(name, str) or not 1 <= len(name) <= 120 for _, name in models):
            raise ValueError("Model IDs must contain 1–120 characters")
        supervisor = data.get("supervisor", {}).get("enabled", False)
        if type(supervisor) is not bool:
            raise ValueError("supervisor.enabled must be a boolean")
        workflow = data.get("workflow", {}).get("mode", "classic")
        if workflow not in WORKFLOWS:
            raise ValueError("workflow.mode must be classic or repair")
        if workflow == "repair" and kind == "simulated":
            raise ValueError("The simulated demo requires the classic workflow")
        return cls(
            repo, state, checks, base_ref, tuple(map(relative_path, writable)), tuple(command),
            integer(limits, "attempts", 3, 1, 10),
            integer(limits, "test_seconds", 20, 1, 600),
            integer(limits, "memory_mib", 384, 96, 8192),
            integer(scheduling, "poll_seconds", 5, 1, 300),
            integer(scheduling, "proposal_seconds", 0, 0, 86400 * 30),
            kind, base_url, models,
            integer(limits, "model_seconds", 120, 1, 1800),
            integer(limits, "max_tokens", 2048, 128, 8192),
            integer(limits, "context_chars", 14_000, 4_000, 64_000),
            supervisor, connection, api_key_env, json_mode, workflow, schema_mode,
        )
