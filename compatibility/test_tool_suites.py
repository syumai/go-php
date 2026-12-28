import tempfile
import unittest
from pathlib import Path

from tool_suites import cases


class TestToolSuites(unittest.TestCase):
    def parse(self, rows):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "report.xml"
            path.write_text(f"<testsuite>{rows}</testsuite>")
            return cases(path)

    def test_same_totals_can_hide_different_cases(self):
        row = '<testcase class="Solver" name="testSolve #1" assertions="2"/>'
        self.assertNotEqual(self.parse(row), self.parse(row.replace("#1", "#2")))
        self.assertNotEqual(self.parse(row), self.parse(row * 2))

    def test_empty_or_unsuccessful_run(self):
        with self.assertRaises(ValueError):
            self.parse("")
        for status in ("skipped", "failure", "error", "warning"):
            with self.subTest(status=status), self.assertRaises(ValueError):
                self.parse(
                    f'<testcase class="A" name="b" assertions="1"><{status}/></testcase>'
                )

    def test_diagnostics_are_not_extra_cases(self):
        result = self.parse(
            '<testcase class="A" name="b" assertions="2"><system-out>note</system-out></testcase>'
        )
        self.assertEqual(result, {("A", "b", 2): 1})
