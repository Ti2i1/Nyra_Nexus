"""Existing read-only output for humans and automation."""

from collections import defaultdict
import json


def write_json(value, stream):
    json.dump(value, stream, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    stream.write("\n")


def write_table(assets, stream):
    stream.write("KEY\tLABEL\tSITE\tQUANTITY\n")
    for row in assets:
        stream.write(f"{row.key}\t{row.label}\t{row.site}\t{row.quantity}\n")


def summarize(assets):
    totals = defaultdict(lambda: {"assets": 0, "quantity": 0})
    for item in assets:
        totals[item.site]["assets"] += 1
        totals[item.site]["quantity"] += item.quantity
    return [{"site": site, **totals[site]} for site in sorted(totals)]
