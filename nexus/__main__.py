"""CLI for operating one Nexus project."""

import argparse
import json
import signal
import sqlite3
import sys
import threading

from . import demo, experiment
from .config import Settings, WORKFLOWS
from .doctor import diagnose
from .engine import Engine
from .sandbox import Sandbox
from .store import Store
from .supervisor import report, scheduled_review


def worker(settings, store, *, once=False, drain=False, stopping=None):
    if stopping is None:
        stopping = threading.Event()

    def stop(signum, frame):
        stopping.set()

    previous = signal.signal(signal.SIGTERM, stop)
    try:
        with store.worker_lock():
            Sandbox(settings).preflight()
            engine = Engine(settings, store)
            engine.start()
            while not stopping.is_set():
                progressed = engine.step()
                if stopping.is_set():
                    break
                pending = not progressed and store.has_queued()
                if not progressed and not pending:
                    engine.propose()
                scheduled_review(settings, store)
                if once:
                    break
                if not progressed:
                    if drain and not pending:
                        break
                    stopping.wait(1 if drain else settings.poll_seconds)
    finally:
        signal.signal(signal.SIGTERM, previous)


def parser():
    cli = argparse.ArgumentParser(prog="nexus")
    cli.add_argument("--config", default="nexus.toml", help="operator-owned TOML configuration")
    commands = cli.add_subparsers(dest="command", required=True)
    submit = commands.add_parser("submit", help="add an authorized development task")
    submit.add_argument("title")
    submit.add_argument("description")
    submit.add_argument("--after", type=int, action="append", default=[],
                        help="require an earlier authorized task to be integrated; repeat for more")
    approve = commands.add_parser("approve", help="move a proposed task into the queue")
    approve.add_argument("id", type=int)
    commands.add_parser("status", help="print persisted tasks as JSON")
    commands.add_parser("report", help="print a compact human review report")
    commands.add_parser("metrics", help="print aggregate journal metrics as JSON")
    events = commands.add_parser("events", help="print detailed events as JSON")
    events.add_argument("--task", type=int)
    events.add_argument("--limit", type=int, default=30)
    run = commands.add_parser("run", help="run the persistent local worker")
    mode = run.add_mutually_exclusive_group()
    mode.add_argument("--once", action="store_true", help="process at most one eligible attempt")
    mode.add_argument("--drain", action="store_true", help="finish queued work and exit")
    example = commands.add_parser("demo", help="run the deterministic reference experiment")
    example.add_argument("directory", help="new directory for the demo project and state")
    doctor = commands.add_parser("doctor", help="check the sandbox and local model from this machine")
    doctor.add_argument("--sandbox-only", action="store_true", help="skip model inference")
    live = commands.add_parser("experiment", help="initialize a development benchmark with a real model")
    live.add_argument("directory", help="new directory for the experiment project and state")
    live.add_argument("--fixture", choices=tuple(experiment.FIXTURES), default="availability",
                      help="development task to run")
    live.add_argument("--model", required=True, help="model ID advertised by the server")
    live.add_argument("--provider", choices=("llama.cpp", "openai-compatible"), default="llama.cpp")
    live.add_argument("--base-url", default="http://127.0.0.1:8080/v1")
    live.add_argument("--connection", choices=("loopback", "wsl2-nat"), default="loopback")
    live.add_argument("--api-key-env", help="name of the NEXUS_* variable holding a local bearer token")
    live.add_argument("--json-mode", action="store_true", help="request a JSON object via response_format")
    live.add_argument("--schema-mode", action="store_true", help="constrain repair and review output via JSON Schema")
    live.add_argument("--attempts", type=int, default=3)
    live.add_argument("--model-seconds", type=int, default=300)
    live.add_argument("--max-tokens", type=int, default=2048)
    live.add_argument("--context-chars", type=int, default=14_000)
    live.add_argument("--workflow", choices=WORKFLOWS, default="classic")
    commands.add_parser("experiment-result", help="print benchmark outcome, runtimes and token counts")
    return cli


def dump(value):
    print(json.dumps(value, ensure_ascii=False, indent=2))


def main(argv=None):
    cli = parser()
    args = cli.parse_args(argv)
    try:
        if args.command == "experiment":
            print(experiment.seed(args))
            return 0
        config = demo.seed(args.directory) if args.command == "demo" else args.config
        settings = Settings.load(config)
        if args.command == "doctor":
            results = diagnose(settings, args.sandbox_only)
            dump(results)
            return 0 if all(value["ok"] for key, value in results.items() if key != "platform") else 1
        with Store(settings.state, settings.repo) as store:
            match args.command:
                case "submit":
                    ident = store.submit(args.title, args.description, after=args.after)
                    if ident is None:
                        raise ValueError("A task with this title already exists")
                    print(ident)
                case "approve":
                    store.approve(args.id)
                case "status":
                    dump(store.tasks())
                case "events":
                    if not 1 <= args.limit <= 10_000:
                        raise ValueError("Limit must be between 1 and 10000")
                    dump(store.history(task=args.task, limit=args.limit))
                case "metrics":
                    dump(store.metrics())
                case "experiment-result":
                    dump(experiment.summary(settings, store))
                case "report":
                    print(report(store))
                case "run":
                    worker(settings, store, once=args.once, drain=args.drain)
                case "demo":
                    worker(settings, store, drain=True)
                    demo.verify(settings, store)
                    print(report(store))
                    print(f"Configuration: {config}")
    except KeyboardInterrupt:
        return 130
    except (OSError, RuntimeError, sqlite3.Error, ValueError, KeyError) as error:
        print(f"nexus: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
