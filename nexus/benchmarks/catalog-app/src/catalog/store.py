"""SQLite entry points for the catalog."""

import sqlite3

from .model import Asset, CatalogError


CREATE = """
CREATE TABLE IF NOT EXISTS assets (
    key TEXT PRIMARY KEY NOT NULL,
    label TEXT NOT NULL,
    site TEXT NOT NULL,
    quantity INTEGER NOT NULL CHECK(quantity BETWEEN 0 AND 1000000)
)
"""
INSERT = "INSERT INTO assets(key, label, site, quantity) VALUES (?, ?, ?, ?)"


class Catalog:
    def __init__(self, path):
        self.connection = sqlite3.connect(path)
        try:
            self.connection.execute(CREATE)
            self.connection.commit()
        except BaseException:
            self.connection.close()
            raise

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.connection.close()

    def add(self, asset):
        try:
            with self.connection:
                self.connection.execute(INSERT, self._values(asset))
        except sqlite3.IntegrityError as exc:
            raise CatalogError("asset key already exists") from exc

    def all(self, site=None):
        sql = "SELECT key, label, site, quantity FROM assets"
        if site is None:
            rows = self.connection.execute(sql + " ORDER BY key")
        else:
            rows = self.connection.execute(sql + " WHERE site=? ORDER BY key", (site,))
        return [Asset(*row) for row in rows]

    def by_key(self, key):
        row = self.connection.execute(
            "SELECT key, label, site, quantity FROM assets WHERE key=?", (key,)
        ).fetchone()
        return Asset(*row) if row else None

    def apply(self, assets, *, replace=False, dry_run=False):
        """Apply one validated batch, or validate the batch without persisting it."""
        raise NotImplementedError

    @staticmethod
    def _values(asset):
        return asset.key, asset.label, asset.site, asset.quantity
