"""Run the reviewed Packagist cases as gphp tests and as a standalone test binary."""

import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

here = Path(__file__).resolve().parent


def check_inventory(cases, versions):
    expected = set((here / "packages.txt").read_text().splitlines())
    if set(cases) != expected or not expected <= versions.keys():
        raise ValueError(f"Review package coverage: missing={sorted(expected - cases.keys())}, "
                         f"new={sorted(cases.keys() - expected)}, unlocked={sorted(expected - versions.keys())}")


def results(output, paths):
    """An early exit(0) or a missing test must not count as a passing operation."""
    lines = output.splitlines()
    return {name: lines.count(f"ok {path}") == 1 and lines.count(f"PASS {name}") == 1
            for name, path in paths.items()}


def main(root, report):
    gphp = os.environ["GPHP"]
    report.mkdir(parents=True, exist_ok=True)
    versions = {p["name"]: p["version"] for p in json.loads((root / "composer.lock").read_text())["packages"]}
    cases = json.loads(subprocess.check_output([gphp, "run", "check.php"], cwd=root, timeout=60))
    check_inventory(cases, versions)
    paths = {}
    (root / "tests").mkdir()
    for name in sorted(cases):
        if not re.fullmatch(r"[a-z0-9_.-]+/[a-z0-9_.-]+", name):
            raise ValueError(name)
        path = f"tests/{name}.test.php"
        paths[name] = path
        (root / path).parent.mkdir(exist_ok=True)
        (root / path).write_text(
            f"""<?php
require __DIR__.'/../../vendor/autoload.php';
$checks = require __DIR__.'/../../cases.php';
if ($checks['{name}'][1]() !== true) {{
    throw new RuntimeException('Unexpected result from {name}');
}}
echo "PASS {name}\\n";
""")
    failed = False
    columns = {}
    with tempfile.TemporaryDirectory() as temp:
        binary = Path(temp).resolve() / "packagist.test"
        for mode in ("source", "binary"):
            if mode == "binary":
                subprocess.run([gphp, "test", "-c", "-o", binary], cwd=root, check=True, timeout=900)
            cmd = [gphp, "test"] if mode == "source" else [binary]
            proc = subprocess.run([*cmd, "-v", "-j", "2"], cwd=root if mode == "source" else temp,
                                  capture_output=True, text=True, timeout=600)
            (report / (mode + ".log")).write_text(proc.stdout + proc.stderr)
            passed = results(proc.stdout, paths)
            columns[mode] = passed
            print(f"{mode}: {sum(passed.values())}/{len(paths)}", flush=True)
            if proc.returncode or not all(passed.values()):
                failed = True
                print(proc.stdout, proc.stderr, file=sys.stderr)
    rows = ["# Packagist operations", "", "| Package | Version | Operation | gphp test | Standalone |",
            "| --- | --- | --- | --- | --- |"]
    records = {}
    for name in paths:
        runs = {mode: column[name] for mode, column in columns.items()}
        records[name] = dict(version=versions[name], operation=cases[name], **runs)
        cells = " | ".join("Pass" if v else "Fail" for v in runs.values())
        rows.append(f"| {name} | {versions[name]} | {cases[name]} | {cells} |")
    (report / "packagist.json").write_text(json.dumps(records, indent=2) + "\n")
    (report / "packagist.md").write_text("\n".join(rows) + "\n")
    return int(failed)


if __name__ == "__main__":
    sys.exit(main(*[Path(arg).resolve() for arg in sys.argv[1:]]))
