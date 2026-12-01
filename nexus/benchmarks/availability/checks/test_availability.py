import sys
import unittest

sys.path.insert(0, "/project/src")

from availability import free_slots, merge_busy


class AvailabilityTests(unittest.TestCase):
    def test_merge_unsorted_intervals(self):
        self.assertEqual(merge_busy([(7, 9), (3, 5), (1, 4), (5, 6), (8, 10)]),
                         [(1, 6), (7, 10)])

    def test_merge_nested_empty_and_duplicate_intervals(self):
        self.assertEqual(merge_busy([(1, 10), (4, 6), (0, 0), (1, 10)]), [(1, 10)])
        self.assertEqual(merge_busy([]), [])

    def test_negative_endpoints_and_touching(self):
        self.assertEqual(merge_busy([(-3, -1), (-1, 2), (-10, -5)]), [(-10, -5), (-3, 2)])

    def test_free_slots_clips_to_window(self):
        self.assertEqual(free_slots((0, 10), [(8, 13), (-6, -2), (3, 5), (-2, 1), (12, 14)]),
                         [(1, 3), (5, 8)])

    def test_free_slots_empty_and_fully_covered(self):
        self.assertEqual(free_slots((2, 6), []), [(2, 6)])
        self.assertEqual(free_slots((2, 2), [(0, 9)]), [])
        self.assertEqual(free_slots((2, 6), [(4, 10), (0, 4)]), [])
        self.assertEqual(free_slots((2, 6), [(1, 2), (4, 4), (6, 8)]), [(2, 6)])

    def test_does_not_mutate_input(self):
        entries = [(8, 9), (1, 5), (3, 6)]
        original = entries.copy()
        merge_busy(entries)
        free_slots((0, 10), entries)
        self.assertEqual(entries, original)

    def test_validates_every_interval_and_window(self):
        with self.assertRaises(ValueError):
            merge_busy([(4, 8), (2, 1)])
        with self.assertRaises(ValueError):
            free_slots((0, 10), [(0, 10), (22, 21)])
        with self.assertRaises(ValueError):
            free_slots((5, 5), [(8, 7)])
        with self.assertRaises(ValueError):
            free_slots((10, 0), [])
