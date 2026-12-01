import sys
import unittest

sys.path.insert(0, "/project/src")

from duration import parse_duration


class DurationTests(unittest.TestCase):
    def test_seconds_and_minutes(self):
        for value, expected in (("25s", 25), ("2m", 120), ("1s", 1)):
            with self.subTest(value=value):
                self.assertEqual(parse_duration(value), expected)

    def test_hours(self):
        self.assertEqual(parse_duration("2h"), 7200)

    def test_multidigit_input(self):
        self.assertEqual(parse_duration("120m"), 7200)
        self.assertEqual(parse_duration("999999999h"), 3599999996400)

    def test_invalid_input(self):
        invalid = (
            "", "2", "1d", " 1h", "1h ", "0s", "-1m", "2.5s", "01s", "1Ｓ", "1000000000s",
            "١s", "1١m",
        )
        for value in invalid:
            with self.subTest(value=value):
                with self.assertRaises(ValueError):
                    parse_duration(value)
