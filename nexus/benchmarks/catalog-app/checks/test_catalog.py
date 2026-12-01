"""Operator-owned acceptance tests for the inventory application."""

from contextlib import redirect_stderr, redirect_stdout
import io
import json
from pathlib import Path
import runpy
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, "/project/src")

from catalog.cli import main
from catalog.model import Asset, CatalogError
from catalog.snapshot import read_snapshot, write_snapshot
from catalog.store import Catalog


A = Asset("A-1", "Reader", "Hall", 2)
B = Asset("B_2", "Spare", "Lab", 0)
UPDATED = Asset("A-1", "Reader ä", "Lab", 5)


def snapshot(*assets):
    return {"version": 1, "assets": [asset.as_dict() for asset in assets]}


class ExistingApplicationTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.db = Path(self.temp.name) / "catalog.sqlite"

    def test_existing_add_list_and_summary(self):
        out = io.StringIO()
        self.assertEqual(main(["--db", str(self.db), "add", "B", "Beta", "Lab", "2"], out=out), 0)
        self.assertEqual(main(["--db", str(self.db), "add", "A", "α", "Lab", "3"], out=out), 0)
        self.assertEqual(main(["--db", str(self.db), "list"], out=out), 0)
        self.assertEqual(out.getvalue(), "KEY\tLABEL\tSITE\tQUANTITY\nA\tα\tLab\t3\nB\tBeta\tLab\t2\n")
        out = io.StringIO()
        self.assertEqual(main(["--db", str(self.db), "summary", "--site", "Lab"], out=out), 0)
        self.assertEqual(json.loads(out.getvalue()), [{"site": "Lab", "assets": 2, "quantity": 5}])

    def test_existing_repository_persists(self):
        with Catalog(self.db) as db:
            db.add(A)
        with Catalog(self.db) as db:
            self.assertEqual(db.by_key(A.key), A)
            self.assertEqual(db.all("Lab"), [])


class SnapshotTests(unittest.TestCase):
    def test_read_valid_and_empty(self):
        self.assertEqual(read_snapshot(io.StringIO(json.dumps(snapshot(B, A)))), [B, A])
        self.assertEqual(read_snapshot(io.StringIO(json.dumps(snapshot()))), [])

    def test_bad_document_and_non_utf8(self):
        for text in ("{", "[]", "null", '{"version":true,"assets":[]}',
                     '{"version":1.0,"assets":[]}', '{"version":2,"assets":[]}',
                     '{"version":1,"assets":{}}', '{"version":1,"assets":[],"extra":1}'):
            with self.subTest(text=text), self.assertRaises(CatalogError):
                read_snapshot(io.StringIO(text))
        with io.TextIOWrapper(io.BytesIO(b"\xff"), encoding="utf-8") as invalid:
            with self.assertRaises(CatalogError):
                read_snapshot(invalid)

    def test_invalid_asset_shape_and_fields(self):
        valid = A.as_dict()
        for row in (None, {}, valid | {"extra": 0}, valid | {"quantity": True}, valid | {"quantity": -1},
                    valid | {"key": "lowercase"}, valid | {"site": " Lab "}, valid | {"label": "line\nbreak"}):
            with self.subTest(row=row), self.assertRaises(CatalogError):
                read_snapshot(io.StringIO(json.dumps({"version": 1, "assets": [row]})))

    def test_duplicate_keys_even_with_different_values(self):
        with self.assertRaises(CatalogError):
            read_snapshot(io.StringIO(json.dumps(snapshot(A, UPDATED))))

    def test_export_is_compact_deterministic_and_unicode_preserving(self):
        out = io.StringIO()
        write_snapshot([B, UPDATED], out)
        want = ('{"assets":[{"key":"A-1","label":"Reader ä","quantity":5,"site":"Lab"},'
                '{"key":"B_2","label":"Spare","quantity":0,"site":"Lab"}],"version":1}\n')
        self.assertEqual(out.getvalue(), want)
        self.assertEqual(read_snapshot(io.StringIO(want)), [UPDATED, B])


class TransactionTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path = Path(self.temp.name) / "db"

    def test_commit_and_empty_batch_count(self):
        with Catalog(self.path) as db:
            self.assertEqual(db.apply([]), 0)
            self.assertEqual(db.apply([B, A]), 2)
        with Catalog(self.path) as db:
            self.assertEqual(db.all(), [A, B])

    def test_conflict_after_new_asset_rolls_back(self):
        with Catalog(self.path) as db:
            db.add(A)
            with self.assertRaises(CatalogError):
                db.apply([B, UPDATED])
            self.assertEqual(db.all(), [A])
            db.add(B)
        with Catalog(self.path) as db:
            self.assertEqual(db.all(), [A, B])

    def test_replace_updates_and_adds(self):
        with Catalog(self.path) as db:
            db.add(A)
            self.assertEqual(db.apply([UPDATED, B], replace=True), 2)
        with Catalog(self.path) as db:
            self.assertEqual(db.all(), [UPDATED, B])

    def test_dry_run_never_persists_inserts_or_updates(self):
        with Catalog(self.path) as db:
            db.add(A)
            self.assertEqual(db.apply([B], dry_run=True), 1)
            self.assertEqual(db.apply([B, UPDATED], replace=True, dry_run=True), 2)
            self.assertEqual(db.all(), [A])
        with Catalog(self.path) as db:
            self.assertEqual(db.all(), [A])

    def test_dry_run_validates_conflicts(self):
        with Catalog(self.path) as db:
            db.add(A)
            with self.assertRaises(CatalogError):
                db.apply([B, UPDATED], dry_run=True)
            self.assertEqual(db.all(), [A])

    def test_input_duplicates_rejected_by_store_in_every_mode(self):
        with Catalog(self.path) as db:
            for replace, dry_run in ((False, False), (True, False), (True, True)):
                with self.subTest(replace=replace, dry_run=dry_run), self.assertRaises(CatalogError):
                    db.apply([A, UPDATED], replace=replace, dry_run=dry_run)
                self.assertEqual(db.all(), [])


class EndToEndTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.directory = Path(self.temp.name)
        self.db = self.directory / "catalog.db"

    def invoke(self, *args, db=None):
        out, err = io.StringIO(), io.StringIO()
        argv = ["catalog", "--db", str(self.db if db is None else db), *map(str, args)]
        with patch.object(sys, "argv", argv), redirect_stdout(out), redirect_stderr(err):
            with self.assertRaises(SystemExit) as result:
                runpy.run_module("catalog", run_name="__main__")
        return result.exception.code, out.getvalue(), err.getvalue()

    def file(self, value):
        path = self.directory / "incoming.json"
        path.write_text(json.dumps(value), encoding="utf-8")
        return path

    def test_import_export_and_restore_via_module_entrypoint(self):
        result, out, err = self.invoke("import", self.file(snapshot(B, A)))
        self.assertEqual((result, err), (0, ""))
        self.assertEqual(json.loads(out), {"count": 2, "dry_run": False})
        self.assertEqual(json.loads(self.invoke("export", "--site", "Lab")[1]), snapshot(B))
        result, out, err = self.invoke("export")
        self.assertEqual((result, err), (0, ""))
        self.assertEqual(json.loads(out), snapshot(A, B))
        other = self.directory / "restored.db"
        restored, _, error = self.invoke("import", self.file(json.loads(out)), db=other)
        self.assertEqual((restored, error), (0, ""))
        self.assertEqual(self.invoke("export", db=other)[1], out)

    def test_cli_errors_and_dry_run_leave_existing_rows(self):
        with Catalog(self.db) as db:
            db.add(A)
        for args in (("import", self.file(snapshot(B, UPDATED))),
                     ("import", self.directory / "missing.json")):
            result, out, err = self.invoke(*args)
            self.assertEqual((result, out), (2, ""))
            self.assertTrue(err.startswith("catalog:"))
        result, out, err = self.invoke("import", self.file(snapshot(B, UPDATED)), "--replace", "--dry-run")
        self.assertEqual((result, err), (0, ""))
        self.assertEqual(json.loads(out), {"count": 2, "dry_run": True})
        self.assertEqual(json.loads(self.invoke("export")[1]), snapshot(A))

    def test_cli_replace_and_empty_import(self):
        with Catalog(self.db) as db:
            db.add(A)
        result, out, err = self.invoke("import", self.file(snapshot(UPDATED, B)), "--replace")
        self.assertEqual((result, err), (0, ""))
        self.assertEqual(json.loads(out), {"count": 2, "dry_run": False})
        result, out, err = self.invoke("import", self.file(snapshot()))
        self.assertEqual((result, err), (0, ""))
        self.assertEqual(json.loads(out), {"count": 0, "dry_run": False})
        self.assertEqual(json.loads(self.invoke("export")[1]), snapshot(UPDATED, B))
