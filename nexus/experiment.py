"""Fixed development tasks for comparing real local model runs."""

from dataclasses import dataclass
import hashlib
import json
from pathlib import Path

from . import demo


TITLE = "Implement interval-based availability"
DESCRIPTION = (
    "Implement merge_busy(intervals) and free_slots(window, intervals) in src/availability.py "
    "using the Python standard library. Inputs use (start, end) tuples of integers, including negative values. "
    "Intervals are half-open [start, end). merge_busy must return the union of input intervals as "
    "sorted (start, end) tuples in a list. Merge both overlapping and touching intervals, ignore "
    "zero-length intervals, and leave the input unchanged. The input may be unsorted. "
    "free_slots must return sorted (start, end) tuples in a list for all non-empty gaps in the window "
    "after subtracting busy intervals, clipping to the bounds of the window. An empty window has no gaps. "
    "Both functions must raise ValueError on any reversed interval; free_slots must also reject a reversed "
    "window. Validate all busy intervals even when outside the window or when the window is empty. "
    "This is a numerical interval library, with no I/O or timezone handling."
)
DURATION_DESCRIPTION = (
    "Implement parse_duration(value: str) in src/duration.py using only the Python standard library. "
    "A valid input starts with an ASCII digit 1 through 9, then has zero to eight more ASCII digits "
    "0 through 9, and ends with exactly one lowercase ASCII suffix: s for seconds, m for minutes, "
    "or h for hours. Consume the entire string. Return seconds as an int using factors 1, 60 and 3600. "
    "For example, 1s returns 1, 2m returns 120, and 2h returns 7200. "
    "Raise ValueError for every other string, including 0s, 01s, empty strings, whitespace, "
    "and non-ASCII digits such as those in ١s or 1١m. "
    "In particular, 0s is invalid even though it has only one digit. "
    "Check the ASCII constraint explicitly, since str.isdigit() alone accepts some non-ASCII digits."
)
CATALOG_DESCRIPTION = (
    "Complete the existing offline SQLite inventory application in src/catalog. "
    "Implement the four unfinished methods in three files: read_snapshot and write_snapshot "
    "in snapshot.py, Catalog.apply in store.py, and snapshot_command in cli.py. "
    "Use the Python standard library and preserve the existing public interfaces and add/list/summary.\n"
    "Snapshot input is a UTF-8 JSON object with exactly version and assets. Version is integer 1 "
    "(reject bool and floats); assets is a list of objects with exactly key, label, site and quantity. "
    "Return a list of validated Asset objects in input order. Reuse Asset validation. "
    "Reject duplicate asset keys, malformed JSON, invalid UTF-8 and invalid shapes with CatalogError. "
    "An empty list is valid. Export version 1 with rows sorted by key and use the existing write_json "
    "and Asset.as_dict helpers for compact deterministic Unicode JSON and a trailing newline.\n"
    "Catalog.apply accepts Asset instances, rejects duplicate keys in the batch even in replace mode, "
    "and returns the number of input rows on success. A pre-existing key is a CatalogError unless "
    "replace=True. With replace=True update the entire matching row and insert new rows. "
    "On any failure the entire batch rolls back. dry_run validates the same conditions including "
    "existing-key conflicts and returns the same count without persisting any inserts or updates.\n"
    "CLI import opens args.source as UTF-8, reads the snapshot, calls apply with both flags and "
    "writes a JSON object with count and dry_run to out. CLI export writes the snapshot for db.all(args.site) "
    "to out. Use the existing main error handling. Use exit status 2 and no stdout on invalid input, "
    "missing files or conflicting keys. Both import and export use the same schema for a round trip."
)
PACKAGE = Path(__file__).parent
UNITTEST = ("/usr/bin/python3", "-m", "unittest", "discover", "-v", "-s", "/checks")


@dataclass(frozen=True)
class Fixture:
    directory: Path
    commit: str
    title: str
    description: str
    check_file: Path
    test_command: tuple[str, ...] = UNITTEST


FIXTURES = {
    "availability": Fixture(
        PACKAGE / "benchmarks" / "availability", "Seed interval availability",
        TITLE, DESCRIPTION, PACKAGE / "benchmarks" / "availability" / "checks" / "test_availability.py",
    ),
    "duration": Fixture(
        PACKAGE / "reference", "Seed duration parser", demo.TITLE,
        DURATION_DESCRIPTION, PACKAGE / "reference" / "checks" / "test_duration.py",
    ),
    "duration-repair": Fixture(
        PACKAGE / "benchmarks" / "duration-repair", "Seed duration validation bug",
        "Repair duration validation",
        "Fix parse_duration in src/duration.py. The numeric part must have one to nine ASCII digits "
        "and its first digit must be 1 through 9. A suffix of s, m or h converts to seconds as before. "
        "Reject invalid strings with ValueError, including 0s, 01s, ١s and 1١m. Keep valid behavior.",
        PACKAGE / "reference" / "checks" / "test_duration.py",
    ),
    "availability-repair": Fixture(
        PACKAGE / "benchmarks" / "availability-repair", "Seed interval boundary bugs",
        "Repair half-open interval boundaries",
        "Fix merge_busy and free_slots in src/availability.py. Keep the existing API. "
        "For half-open intervals merge overlapping or touching intervals, ignore zero-length intervals, "
        "and reject reversed ones. free_slots computes the nonempty complement inside its window. "
        "Reject reversed windows and validate every input interval even for an empty window. "
        "Keep negative endpoints, sorted output and unchanged inputs.",
        PACKAGE / "benchmarks" / "availability" / "checks" / "test_availability.py",
    ),
    "catalog-app": Fixture(
        PACKAGE / "benchmarks" / "catalog-app", "Seed offline inventory CLI",
        "Complete transactional snapshot support in the inventory CLI", CATALOG_DESCRIPTION,
        PACKAGE / "benchmarks" / "catalog-app" / "checks" / "test_catalog.py",
        ("/usr/bin/python3", "/checks/run_catalog.py"),
    ),
}


def seed(args):
    def quote(value):
        return json.dumps(value, ensure_ascii=False)

    key_setting = f"api_key_env = {quote(args.api_key_env)}\n" if args.api_key_env else ""
    spec = FIXTURES[args.fixture]
    configuration = f"""[project]
repo = "repo"
state = "state"
checks = "checks"
writable = ["src"]
test_command = {quote(spec.test_command)}

[model]
provider = {quote(args.provider)}
base_url = {quote(args.base_url)}
connection = {quote(args.connection)}
name = {quote(args.model)}
json_mode = {str(args.json_mode or args.schema_mode).lower()}
schema_mode = {str(args.schema_mode).lower()}
{key_setting}
[limits]
attempts = {args.attempts}
model_seconds = {args.model_seconds}
max_tokens = {args.max_tokens}
context_chars = {args.context_chars}

[workflow]
mode = {quote(args.workflow)}

[scheduling]
proposal_seconds = 0

[supervisor]
enabled = false
"""
    return demo.seed_project(args.directory, spec.directory, spec.commit, configuration,
                             spec.title, spec.description, checks=spec.check_file.parent)


def summary(settings, store):
    task = dict(store.db.execute("SELECT * FROM tasks WHERE id=1").fetchone() or {})
    fixture = next((name for name, spec in FIXTURES.items() if spec.title == task.get("title")), None)
    if fixture is None or settings.provider == "simulated":
        raise ValueError("This state does not belong to a real-model experiment")
    checks_file = FIXTURES[fixture].check_file.name
    first = store.db.execute(
        "SELECT time, data FROM events WHERE task=1 AND kind='started' ORDER BY id LIMIT 1"
    ).fetchone()
    last = store.db.execute(
        "SELECT time FROM events WHERE task=1 AND kind IN ('completed','failed') ORDER BY id DESC LIMIT 1"
    ).fetchone()
    return {
        "experiment": f"{fixture}-v1",
        "provider": settings.provider,
        "role_models": dict(settings.models),
        "connection": settings.connection,
        "workflow": settings.workflow,
        "json_mode": settings.json_mode,
        "schema_mode": settings.schema_mode,
        "attempt_limit": settings.attempts,
        "completion_token_limit": settings.max_tokens,
        "context_chars": settings.context_chars,
        "model_seconds_limit": settings.model_seconds,
        "checks_sha256": hashlib.sha256(
            (settings.checks / checks_file).read_bytes()
        ).hexdigest(),
        "check_files_sha256": {
            path.name: hashlib.sha256(path.read_bytes()).hexdigest()
            for path in sorted(settings.checks.glob("*.py"))
        },
        "task_sha256": hashlib.sha256(task["description"].encode()).hexdigest(),
        "initial_commit": json.loads(first["data"])["base"] if first else None,
        "status": task["status"],
        "attempts": task["attempts"],
        "integration_commit": task["result"],
        "elapsed_seconds": round(last["time"] - first["time"], 3) if first and last else None,
        "events": store.metrics(task=1),
    }
