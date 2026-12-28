import unittest

from packagist import check_inventory, results, here


class PackagistTests(unittest.TestCase):
    def test_inventory(self):
        packages = dict.fromkeys((here / "packages.txt").read_text().splitlines())
        check_inventory(packages, packages)
        smaller = packages.copy()
        smaller.popitem()
        with self.assertRaises(ValueError):
            check_inventory(smaller, packages)
        with self.assertRaises(ValueError):
            check_inventory(packages, smaller)

    def test_complete_run(self):
        paths = {"a/b": "tests/a/b.test.php"}
        status, marker = "ok tests/a/b.test.php\n", "PASS a/b\n"
        self.assertTrue(results(status + marker, paths)["a/b"])
        for output in ("", status, marker, status + marker * 2, "FAIL tests/a/b.test.php\n" + marker):
            with self.subTest(output=output):
                self.assertFalse(results(output, paths)["a/b"])
