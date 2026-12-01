"""Reproduce the local 4B/9B mentor experiment without using paid APIs."""

import argparse
from dataclasses import replace
import json
import os
from pathlib import Path
import time

from . import experiment
from .__main__ import worker
from .campaign import audit
from .config import Settings
from .engine import compact_failure
from .git import Repository
from .hybrid import INSTRUCTION, Route, dispatch, handoff, learn, packet
from .memory import for_task
from .provider import LocalProvider
from .sandbox import Sandbox
from .store import Store


FIXTURE = "availability-repair"


def carry_candidate(root, settings, store):
    baseline = json.loads((root / "baseline.json").read_text())
    candidate = next(event for event in reversed(baseline["events"]) if event["kind"] == "candidate")
    failure = next(event for event in reversed(baseline["events"]) if event["kind"] == "test_failed")
    if candidate["data"]["commit"] != failure["data"]["commit"]:
        raise ValueError("The previous candidate does not match the recorded test failure")
    original = Repository(Settings.load(root / "baseline" / "nexus.toml"))
    current = Repository(settings)
    original_sha = candidate["data"]["commit"]
    relative = "src/availability.py"
    with store.worker_lock():
        current.initialize()
        base = current.head()
        if base != candidate["data"]["base"]:
            raise ValueError("The previous candidate belongs to a different baseline")
        task = {"id": 1, "attempts": 99, "base": base}
        path = current.checkout(task)
        try:
            copied = current.candidate(path, task, [
                {"path": relative, "content": original.git("show", f"{original_sha}:{relative}")}
            ])
        finally:
            current.cleanup(path)
        if copied != original_sha:
            raise ValueError("Could not reproduce the exact previous candidate commit")
        store.event("candidate", "Carried forward previous local candidate", 1, 0,
                    commit=copied, base=base)
        store.event("test_failed", failure["detail"], 1, 0, **failure["data"])


def develop(args, mentor=None):
    trial = argparse.Namespace(
        directory=args.root / args.phase,
        fixture=FIXTURE, model="local-4b", provider="llama.cpp", base_url=args.base_url,
        connection="loopback", api_key_env=None, json_mode=True, schema_mode=True,
        attempts=1, model_seconds=300, max_tokens=1700, context_chars=14000, workflow="repair",
    )
    started = time.monotonic()
    settings = Settings.load(experiment.seed(trial))
    with Store(settings.state, settings.repo) as store:
        if args.phase == "continue":
            carry_candidate(args.root, settings, store)
        fingerprint = None
        if mentor:
            label = "local-9b+probe" if args.phase in {"evidence", "continue"} else "local-9b"
            ticket = packet(store, 1, f"Pass on the recorded {label} assistance for the interval repair.")
            fingerprint = ticket["fingerprint"]
            route = Route(label, "local-9b", "NEXUS_RESEARCH_LOCAL", 1, 15000, 1, 0, 0, 800, 1)
            os.environ["NEXUS_RESEARCH_LOCAL"] = "bound-to-local-research-adapter"
            try:
                dispatch(store, fingerprint, [route], call=lambda *_: mentor)
            finally:
                del os.environ["NEXUS_RESEARCH_LOCAL"]
            handoff(store, fingerprint, 1)
        worker(settings, store, drain=True)
        summary = experiment.summary(settings, store)
        sha = summary["integration_commit"]
        independent = audit(settings, sha, FIXTURE) if sha else None
        evidence = None
        retrieval = None
        if fingerprint and independent and independent["passed"]:
            evidence = learn(settings, store, fingerprint, 1, FIXTURE,
                             "Skip empty intervals, merge adjacent intervals and validate reversed endpoints "
                             "even if a window is empty.", "half-open availability interval validation")
            next_task = store.submit("Review half-open interval availability", "Check related interval inputs.",
                                     proposed=True)
            task = next(item for item in store.tasks() if item["id"] == next_task)
            retrieval = for_task(store, task)
        return {
            "development": summary, "independent": independent,
            "verified_lesson": evidence, "retrieval_for_followup": retrieval,
            "events": list(reversed(store.history(limit=100))),
            "wall_seconds": round(time.monotonic() - started, 3),
        }


def advise(args):
    settings = Settings.load(args.root / "baseline" / "nexus.toml")
    settings = replace(settings, base_url=args.base_url, max_tokens=800, model_seconds=240,
                       json_mode=True, schema_mode=False)
    with Store(settings.state, settings.repo) as store:
        feedback = [compact_failure(event["detail"]) for event in
                    store.history(task=1, kinds=("test_failed", "test_passed", "rejected"), limit=1)]
    source = (experiment.FIXTURES[FIXTURE].directory / "src" / "availability.py").read_text()
    result = LocalProvider(settings).complete("local-9b", "mentor", INSTRUCTION +
        " Give the smaller implementation model a precise checklist of which existing conditions need "
        "changing and which already implement the specification. Keep tasks empty and omit files.", {
            "contract": experiment.FIXTURES[FIXTURE].description,
            "baseline_source": source, "last_local_candidate_test_result": feedback,
        })
    return {
        "answer": result.data, "input_tokens": result.prompt_tokens,
        "output_tokens": result.completion_tokens, "seconds": result.seconds, "model": result.model,
    }


def probe(args):
    """Test the mentor's specific one-line claim without touching the integration ref."""
    mentor = json.loads((args.root / "mentor.json").read_text())
    advice = mentor["answer"]["advice"]
    if "start >= end" not in advice or "start > end" not in advice:
        raise ValueError("This probe applies only to the recorded comparison advice")
    settings = Settings.load(args.root / "baseline" / "nexus.toml")
    repo = Repository(settings)
    with Store(settings.state, settings.repo) as store, store.worker_lock():
        base = repo.git("rev-parse", "HEAD").strip()
        task = {"id": 1, "attempts": 99, "base": base}
        unchanged = repo.head()
        path = repo.checkout(task)
        try:
            relative = "src/availability.py"
            source = (path / relative).read_text()
            old = "if start >= end:"
            if source.count(old) != 1:
                raise ValueError("Unexpected baseline")
            draft = repo.candidate(path, task, [{"path": relative, "content": source.replace(old, "if start > end:")}])
            result = Sandbox(settings).execute(path)
        finally:
            repo.cleanup(path)
        if repo.head() != unchanged:
            raise RuntimeError("The study's integration ref changed during the probe")
        return {
            "base": base, "draft": draft, "edit": "if start >= end: -> if start > end:",
            "accepted": result.code == 0 and not result.reason, "test_output": result.output,
            "exit_code": result.code, "reason": result.reason,
        }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("baseline", "mentor", "probe", "guided", "evidence", "continue"))
    parser.add_argument("root", type=Path)
    parser.add_argument("--base-url", default="http://127.0.0.1:18137/v1")
    args = parser.parse_args()
    args.root.mkdir(parents=True, exist_ok=True)
    file = args.root / f"{args.phase}.json"
    if file.exists():
        parser.error(f"Experiment phase already exists: {file}")
    if args.phase == "mentor":
        result = advise(args)
    elif args.phase == "probe":
        result = probe(args)
    else:
        response = None
        if args.phase in {"guided", "evidence", "continue"}:
            response = json.loads((args.root / "mentor.json").read_text())
        if args.phase == "evidence":
            counterexample = json.loads((args.root / "probe.json").read_text())
            if counterexample["accepted"]:
                parser.error("Evidence phase requires a failed mentor probe")
            failures = [line for line in counterexample["test_output"].splitlines()
                        if line.endswith(("... FAIL", "... ERROR"))]
            response["answer"]["advice"] = (
                "The sandbox disproved the mentor's claim that empty intervals are filtered naturally. "
                "Changing only start >= end to start > end failed: "
                + ", ".join(line.split()[0] for line in failures)
                + ". Skip start == end separately and check all remaining contract clauses against the original code."
            )
        if args.phase == "continue":
            if json.loads((args.root / "probe.json").read_text())["accepted"]:
                parser.error("Continue requires the recorded negative test of the mentor's comparison")
            response["answer"]["advice"] = (
                "Keep the earlier implementation's successful touching-interval behavior. "
                "Its two remaining test failures concern empty intervals. The sandbox disproved "
                "the suggestion that changing >= to > alone filters them. Add an explicit skip for "
                "start == end while continuing to reject start > end. Preserve the rest of the draft."
            )
        result = develop(args, response)
    with file.open("x", encoding="utf-8") as stream:
        json.dump(result, stream, ensure_ascii=False, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
