"""Measure independently verified development tasks per wall-clock hour."""

import argparse
from dataclasses import replace
import hashlib
import json
from pathlib import Path
import tempfile
import time

from . import experiment
from .__main__ import worker
from .config import Settings, WORKFLOWS
from .git import Repository
from .sandbox import Sandbox
from .store import Store


AUDITS = {
    "duration": ("duration.py", 1),
    "duration-repair": ("duration.py", 1),
    "availability": ("availability.py", 1),
    "availability-repair": ("availability.py", 1),
    "catalog-app": ("catalog.py", 2),
}
AUDIT_DIRECTORY = Path(__file__).parent / "benchmarks" / "audits"


def audit(settings, sha, fixture, *, require_integration_head=True):
    name, count = AUDITS[fixture]
    contents = (AUDIT_DIRECTORY / name).read_bytes()
    repo = Repository(settings)
    if require_integration_head and repo.head() != sha:
        raise ValueError("The reported integration commit is not the integration head")
    with tempfile.TemporaryDirectory(prefix="nexus-audit-", dir=settings.state) as directory:
        root = Path(directory)
        checks = root / "checks"
        checks.mkdir()
        (checks / name).write_bytes(contents)
        checkout = root / "candidate"
        repo.git("worktree", "add", "--detach", str(checkout), sha)
        try:
            audit_settings = replace(settings, checks=checks,
                                     test_command=("/usr/bin/python3", f"/checks/{name}"))
            result = Sandbox(audit_settings).execute(checkout)
        finally:
            repo.cleanup(checkout)
    return {
        "commit": sha, "checks_sha256": hashlib.sha256(contents).hexdigest(),
        "passed": (result.code == 0 and not result.reason
                   and result.output.rstrip().endswith(f"\nNEXUS AUDIT PASSED: {count}")),
        "exit_code": result.code, "reason": result.reason, "output": result.output,
    }


def trial(args, fixture, directory):
    task_args = argparse.Namespace(**vars(args))
    task_args.directory = str(directory)
    task_args.fixture = fixture
    settings = Settings.load(experiment.seed(task_args))
    with Store(settings.state, settings.repo) as store:
        worker(settings, store, drain=True)
        result = experiment.summary(settings, store)
    holdout = (audit(settings, result["integration_commit"], fixture)
               if result["status"] == "completed" and result["integration_commit"] else None)
    return {"development": result, "independent_audit": holdout}


def metrics(results, budget, elapsed, planned):
    verified = sum(row["counted"] for row in results)
    return {
        "wall_seconds": round(elapsed, 3), "budget_seconds": budget, "tasks_planned": planned,
        "tasks_started": len(results), "tasks_not_started": planned - len(results),
        "tasks_finished_after_budget": sum(not row["within_budget"] for row in results),
        "verified_within_budget": verified,
        "verified_tasks_per_wall_hour": round(3600 * verified / elapsed, 3) if elapsed else None,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, help="new directory for Git, state and results")
    parser.add_argument("--model", required=True, help="model ID advertised by the server")
    parser.add_argument("--fixture", action="append", choices=AUDITS, help="repeat for each task in order")
    parser.add_argument("--repeat", type=int, default=1)
    parser.add_argument("--budget-seconds", type=int, default=3600)
    parser.add_argument("--provider", choices=("llama.cpp", "openai-compatible"), default="llama.cpp")
    parser.add_argument("--base-url", default="http://127.0.0.1:8080/v1")
    parser.add_argument("--connection", choices=("loopback", "wsl2-nat"), default="loopback")
    parser.add_argument("--api-key-env")
    parser.add_argument("--workflow", choices=WORKFLOWS, default="repair")
    parser.add_argument("--schema-mode", action=argparse.BooleanOptionalAction, default=True)
    parser.add_argument("--attempts", type=int, default=1)
    parser.add_argument("--model-seconds", type=int, default=600)
    parser.add_argument("--max-tokens", type=int, default=3072)
    parser.add_argument("--context-chars", type=int, default=18000)
    args = parser.parse_args()
    args.json_mode = False
    if args.repeat < 1 or args.budget_seconds < 1:
        parser.error("--repeat and --budget-seconds must be positive")
    fixtures = (args.fixture or ["duration-repair", "availability-repair", "catalog-app"]) * args.repeat
    root = args.directory.resolve()
    try:
        root.mkdir(mode=0o700)
    except OSError as error:
        parser.exit(2, f"{error}\n")
    report = {
        "schema": 1, "model": args.model, "model_server_preloaded": True,
        "suite": fixtures, "trials": [],
    }
    started = time.monotonic()
    try:
        for index, fixture in enumerate(fixtures, 1):
            admitted = time.monotonic() - started
            if admitted >= args.budget_seconds:
                break
            directory = root / f"{index:03d}-{fixture}"
            try:
                result = trial(args, fixture, directory)
            except (OSError, RuntimeError, ValueError) as error:
                result = {"infrastructure_error": str(error)}
            elapsed = time.monotonic() - started
            independent = result.get("independent_audit")
            within = elapsed <= args.budget_seconds
            counted = bool(independent and independent["passed"] and within)
            report["trials"].append({
                "fixture": fixture, "directory": directory.name, "counted": counted,
                "within_budget": within, "completed_at_seconds": round(elapsed, 3),
                "wall_seconds": round(elapsed - admitted, 3), **result,
            })
            print(f"{fixture}: {'verified' if counted else 'not counted'} ({elapsed - admitted:.1f} s)",
                  flush=True)
    finally:
        report["metrics"] = metrics(report["trials"], args.budget_seconds,
                                    time.monotonic() - started, len(fixtures))
        with (root / "results.json").open("x", encoding="utf-8") as output:
            json.dump(report, output, ensure_ascii=False, indent=2)
            output.write("\n")
    return int(any("infrastructure_error" in row for row in report["trials"]))


if __name__ == "__main__":
    raise SystemExit(main())
