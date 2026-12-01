import random
import sys
import unittest

sys.path.insert(0, "/project/src")
from availability import free_slots, merge_busy


def segments(points):
    result = []
    for point in sorted(points):
        if result and result[-1][1] == point:
            result[-1] = (result[-1][0], point + 1)
        else:
            result.append((point, point + 1))
    return result


class Audit(unittest.TestCase):
    def test_independent_coverage(self):
        rng = random.Random(20261201)
        for _ in range(500):
            intervals = [tuple(sorted(rng.choices(range(-6, 7), k=2))) for _ in range(rng.randrange(9))]
            initial = intervals[:]
            left, right = sorted(rng.choices(range(-7, 8), k=2))
            occupied = {point for start, end in intervals for point in range(start, end)}
            with self.subTest(intervals=intervals, window=(left, right)):
                self.assertEqual(merge_busy(intervals), segments(occupied))
                self.assertEqual(free_slots((left, right), intervals), segments(set(range(left, right)) - occupied))
                self.assertEqual(intervals, initial)


result = unittest.main(exit=False, verbosity=2).result
if not result.wasSuccessful() or result.skipped:
    raise SystemExit(1)
print(f"NEXUS AUDIT PASSED: {result.testsRun}")
