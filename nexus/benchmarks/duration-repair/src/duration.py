"""Convert compact durations to seconds."""

_FACTORS = {"s": 1, "m": 60, "h": 3600}


def parse_duration(value):
    """Parse a positive integer of at most nine digits followed by s, m or h."""
    digits, suffix = value[:-1], value[-1:]
    if suffix not in _FACTORS or not 1 <= len(digits) <= 9 or not digits.isdigit():
        raise ValueError("invalid duration")
    return int(digits) * _FACTORS[suffix]
