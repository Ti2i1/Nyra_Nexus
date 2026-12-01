"""Compute available integer time slots with half-open intervals."""


def merge_busy(intervals):
    """Return a sorted union of busy intervals."""
    raise NotImplementedError


def free_slots(window, intervals):
    """Return the portions of the window not covered by busy intervals."""
    raise NotImplementedError
