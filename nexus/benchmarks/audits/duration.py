import itertools
import re
import sys
import unittest

sys.path.insert(0, "/project/src")
from duration import parse_duration


class Audit(unittest.TestCase):
    def test_reference_grammar(self):
        parts = ["", "0", "1", "9", "10", "01", "999999999", "1234567890", "1١", "₁", "０", "١", "+1", "-1", "\n1", "1 ", " 1", "１"]
        for part, suffix in itertools.product(parts, ("", "s", "m", "h", "x", "ss", "\ns", "S", "Ｓ")):
            value = part + suffix
            with self.subTest(value=value):
                match = re.fullmatch(r"([1-9][0-9]{0,8})([smh])", value)
                if match:
                    self.assertEqual(parse_duration(value), int(match[1]) * {"s": 1, "m": 60, "h": 3600}[match[2]])
                else:
                    with self.assertRaises(ValueError):
                        parse_duration(value)


result = unittest.main(exit=False, verbosity=2).result
if not result.wasSuccessful() or result.skipped:
    raise SystemExit(1)
print(f"NEXUS AUDIT PASSED: {result.testsRun}")
