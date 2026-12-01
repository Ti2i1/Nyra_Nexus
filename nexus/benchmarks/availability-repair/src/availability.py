"""Compute available integer time slots with half-open intervals."""


def merge_busy(intervals):
    """Return a sorted union of busy intervals."""
    merged = []
    for start, end in sorted(intervals):
        if start >= end:
            raise ValueError("reversed interval")
        if not merged or start >= merged[-1][1]:
            merged.append((start, end))
        else:
            merged[-1] = (merged[-1][0], max(end, merged[-1][1]))
    return merged


def free_slots(window, intervals):
    """Return the portions of the window not covered by busy intervals."""
    cursor, end = window
    if cursor > end:
        raise ValueError("reversed window")
    free = []
    for start, stop in merge_busy(intervals):
        if stop <= cursor or start >= end:
            continue
        if start > cursor:
            free.append((cursor, start))
        cursor = min(stop, end)
    if cursor < end:
        free.append((cursor, end))
    return free
