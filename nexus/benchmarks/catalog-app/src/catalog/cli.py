"""Existing command line and hooks for snapshot operations."""

import argparse
from pathlib import Path
import sqlite3
import sys

from .model import Asset, CatalogError
from .report import summarize, write_json, write_table
from .snapshot import read_snapshot, write_snapshot
from .store import Catalog


def parser():
    command = argparse.ArgumentParser(prog="catalog")
    command.add_argument("--db", required=True, type=Path)
    sub = command.add_subparsers(dest="command", required=True)
    add = sub.add_parser("add")
    add.add_argument("key")
    add.add_argument("label")
    add.add_argument("site")
    add.add_argument("quantity", type=int)
    listing = sub.add_parser("list")
    listing.add_argument("--site")
    summary = sub.add_parser("summary")
    summary.add_argument("--site")
    importing = sub.add_parser("import")
    importing.add_argument("source", type=Path)
    importing.add_argument("--replace", action="store_true")
    importing.add_argument("--dry-run", action="store_true")
    export = sub.add_parser("export")
    export.add_argument("--site")
    return command


def main(argv=None, *, out=None, err=None):
    out = sys.stdout if out is None else out
    err = sys.stderr if err is None else err
    args = parser().parse_args(argv)
    try:
        with Catalog(args.db) as db:
            if args.command == "add":
                db.add(Asset(args.key, args.label, args.site, args.quantity))
            elif args.command == "list":
                write_table(db.all(args.site), out)
            elif args.command == "summary":
                write_json(summarize(db.all(args.site)), out)
            else:
                snapshot_command(args, db, out)
    except (CatalogError, OSError, sqlite3.Error) as exc:
        print(f"catalog: {exc}", file=err)
        return 2
    return 0


def snapshot_command(args, db, out):
    """Dispatch import and export without changing older CLI commands."""
    raise NotImplementedError
