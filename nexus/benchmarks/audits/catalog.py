"""Additional stateful cases prepared independently of model proposals."""

import io
import json
from pathlib import Path
import random
import sys
import tempfile
import unittest

sys.path.insert(0, "/project/src")
from catalog.cli import main
from catalog.model import Asset, CatalogError
from catalog.snapshot import read_snapshot, write_snapshot
from catalog.store import Catalog


class InventoryAudit(unittest.TestCase):
    def test_batch_matrix_against_dictionary_oracle(self):
        randomizer = random.Random(20261201)
        for index in range(32):
            with self.subTest(case=index), tempfile.TemporaryDirectory() as directory:
                db_path = Path(directory) / "state"
                initial = {f"K{k}": Asset(f"K{k}", "Old", "A", k) for k in range(index % 4)}
                ids = randomizer.sample(range(8), index % 6)
                rows = [Asset(f"K{k}", f"Neue Geräte {k}", "B", k * 17) for k in ids]
                replace, dry_run = bool(index & 1), bool(index & 2)
                conflict = any(row.key in initial for row in rows) and not replace
                with Catalog(db_path) as db:
                    for current in initial.values():
                        db.add(current)
                    if conflict:
                        with self.assertRaises(CatalogError):
                            db.apply(rows, replace=replace, dry_run=dry_run)
                    else:
                        self.assertEqual(db.apply(rows, replace=replace, dry_run=dry_run), len(rows))
                oracle = initial.copy()
                if not conflict and not dry_run:
                    oracle.update((row.key, row) for row in rows)
                with Catalog(db_path) as db:
                    self.assertEqual(db.all(), [oracle[key] for key in sorted(oracle)])
                    out = io.StringIO()
                    write_snapshot(db.all(), out)
                    self.assertEqual(read_snapshot(io.StringIO(out.getvalue())), db.all())

    def test_failed_cli_import_of_invalid_tail_keeps_database(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            path = root / "db"
            import_file = root / "incoming.json"
            import_file.write_text(json.dumps({"assets": [{"key": "V", "label": "Valid", "site": "LAB",
                                                           "quantity": 0}, {"key": "BROKEN"}], "version": 1}),
                                   encoding="utf-8")
            output, error = io.StringIO(), io.StringIO()
            self.assertEqual(main(["--db", str(path), "import", str(import_file)], out=output, err=error), 2)
            self.assertEqual(output.getvalue(), "")
            self.assertIn("catalog:", error.getvalue())
            with Catalog(path) as db:
                self.assertEqual(db.all(), [])


result = unittest.main(exit=False, verbosity=2).result
if not result.wasSuccessful() or result.skipped:
    raise SystemExit(1)
print(f"NEXUS AUDIT PASSED: {result.testsRun}")
