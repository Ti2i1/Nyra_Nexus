"""Prepare and run the deterministic duration-parser experiment."""

from pathlib import Path
import shutil

from .config import Settings
from .engine import Engine
from .git import GIT_ENV
from .process import run
from .store import Store


TITLE = "Implement parse_duration"
DESCRIPTION = (
    "Implement parse_duration(value: str) in src/duration.py. Convert strictly positive "
    "ASCII integers of at most nine digits with one suffix (s, m, h) to seconds. Reject invalid strings, "
    "including leading zeroes, with ValueError. Match the entire input."
)

TOML = """[project]
repo = "repo"
state = "state"
checks = "checks"
writable = ["src"]
test_command = ["/usr/bin/python3", "-m", "unittest", "discover", "-v", "-s", "/checks"]

[model]
provider = "simulated"
name = "fixture-v1"

[limits]
attempts = 3

[scheduling]
proposal_seconds = 3600
"""


def seed(directory):
    reference = Path(__file__).with_name("reference")
    return seed_project(directory, reference, "Seed duration parser", TOML, TITLE, DESCRIPTION)


def seed_project(directory, fixture, commit, configuration, title, description, *, checks=None):
    directory = Path(directory).resolve()
    directory.mkdir(mode=0o700, parents=True)
    repo = directory / "repo"
    shutil.copytree(fixture / "src", repo / "src", ignore=shutil.ignore_patterns("__pycache__"))
    shutil.copytree(checks or fixture / "checks", directory / "checks",
                    ignore=shutil.ignore_patterns("__pycache__"))
    date = "@1735689600 +0000"
    env = GIT_ENV | {"GIT_AUTHOR_DATE": date, "GIT_COMMITTER_DATE": date}
    for arguments in (
        ["init", "--initial-branch=main", "--object-format=sha1", "--template="],
        ["add", "src"], ["commit", "--no-gpg-sign", "-m", commit],
    ):
        result = run(["/usr/bin/git", "-c", "core.hooksPath=/dev/null", *arguments],
                     cwd=repo, env=env)
        if result.code or result.reason:
            raise RuntimeError(result.reason or result.output)
    config = directory / "nexus.toml"
    config.write_text(configuration, encoding="utf-8")
    settings = Settings.load(config)
    with Store(settings.state, settings.repo) as store:
        store.submit(title, description)
    return config


def verify(settings, store):
    events = store.history(limit=100)
    tasks = store.tasks()
    reference_task = tasks[0]
    required = ("test_failed", "test_passed", "review_approved", "completed", "proposal")
    if (reference_task["status"] != "completed" or reference_task["attempts"] != 2
            or not any(task["status"] == "proposed" for task in tasks)
            or any(not any(event["kind"] == kind for event in events) for kind in required)
            or Engine(settings, store).repository.head() != reference_task["result"]):
        raise RuntimeError("Demo did not complete the expected repair and integration. Inspect events.")
