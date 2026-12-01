"""Keep acceptance feedback within the sandbox output budget."""

import sys
import unittest


class Result(unittest.TestResult):
    def __init__(self):
        super().__init__()
        self.passed = []

    def addSuccess(self, test):
        super().addSuccess(test)
        self.passed.append(test.id())


suite = unittest.defaultTestLoader.discover("/checks", pattern="test_catalog.py")
result = suite.run(Result())
for test in result.passed:
    print("PASS:", test)
for label, problems in (("FAIL", result.failures), ("ERROR", result.errors)):
    for test, detail in problems[:32]:
        print("=" * 50)
        print(f"{label}: {test}"[:220])
        print(detail.rstrip().splitlines()[-1][:160])
    if len(problems) > 32:
        print(f"{len(problems) - 32} more {label} results")
print(f"Ran {result.testsRun} tests; passed={len(result.passed)}; "
      f"failures={len(result.failures)}; errors={len(result.errors)}")
sys.exit(0 if result.wasSuccessful() and result.testsRun else 1)
