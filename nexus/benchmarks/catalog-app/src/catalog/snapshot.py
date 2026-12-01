"""Versioned JSON snapshots exchanged by the CLI and the catalog."""

import json

from .model import Asset, CatalogError
from .report import write_json


def read_snapshot(stream):
    """Read and validate a snapshot, returning a list of Asset instances."""
    raise NotImplementedError


def write_snapshot(assets, stream):
    """Write a version-1 snapshot sorted by asset key."""
    raise NotImplementedError
