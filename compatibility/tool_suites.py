"""Compare pinned tools' own PHPUnit cases on PHP CLI and gphp."""

from collections import Counter
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import xml.etree.ElementTree as ET

HERE = Path(__file__).resolve().parent
PROJECT = HERE / "tools"
SUITES = {
    "composer/composer": {
        "Dependency resolution": "DependencyResolver/*Test.php",
        "Packages and locks": "Package/*Test.php Package/Dumper/*Test.php Package/Loader/ArrayLoaderTest.php Package/Loader/ValidatingArrayLoaderTest.php Package/Version/VersionSelectorTest.php Package/Version/VersionParserTest.php Package/Version/VersionBumperTest.php",
        "Repositories": "Repository/ArrayRepositoryTest.php Repository/CompositeRepositoryTest.php Repository/FilterRepositoryTest.php Repository/InstalledRepositoryTest.php Repository/RepositorySetTest.php Repository/RepositoryUtilsTest.php",
        "JSON and schema": "Json/*Test.php",
        "Policy and platform filters": "Policy/*Test.php Filter/PlatformRequirementFilter/*Test.php",
        "Class loading": "Autoload/ClassLoaderTest.php InstalledVersionsTest.php",
        "Configuration": "Config/JsonConfigSourceTest.php",
        "Install": "Command/InstallCommandTest.php",
        "Require": "Command/RequireCommandTest.php",
        "Validate": "Command/ValidateCommandTest.php",
        "Update": "Command/UpdateCommandTest.php",
    },
    "composer/semver": {"Version constraints": "**/*Test.php"},
}


FILTERS = {
    # Two fixtures call Git through proc_open to inspect a local path repository.
    "Dependency resolution": r"/^(?!.*partial-update-unfixes-path-repo)/",
    # These fallback tests depend on PCRE JIT behavior at a low backtrack limit.
    "Require": r"/^(?!.*::testUpdateFileFallbackMatchesManipulator)/",
    "Configuration": r"/^(?!.*::testPropertyFallbackMatchesManipulator)/",
    # WASI lacks chmod and ext-curl. The latter changes Composer's console output.
    "Validate": r"/^(?!.*::testUnaccessibleFile)/",
    "Update": r"/::test(UpdateLockRepairsConflictedContentHash|InteractiveModeThrows.*)$/",
}

# Exact counts for the reviewed lock. Catch coverage loss on both engines.
BASELINE = {
    "Dependency resolution": (222, 430),
    "Packages and locks": (355, 544),
    "Repositories": (41, 115),
    "JSON and schema": (245, 453),
    "Policy and platform filters": (192, 413),
    "Class loading": (70, 80),
    "Configuration": (47, 131),
    "Install": (9, 13),
    "Require": (16, 29),
    "Validate": (5, 5),
    "Update": (3, 4),
    "Version constraints": (2309, 7130),
}


def checkout(project, package):
    source = package["source"]
    dest = project / "upstream"
    subprocess.run(["git", "init", "-q", dest], check=True)
    for command in (
        ["fetch", "-q", "--depth=1", "--no-tags", source["url"], source["reference"]],
        ["checkout", "-q", "--detach", source["reference"]],
    ):
        subprocess.run(["git", "-C", dest, *command], check=True)
    if package["name"] == "composer/composer":
        # Upstream bootstrap expects a local autoloader and writes InstalledVersions.
        # Delegate to the locked gphp install without modifying its vendor tree.
        shutil.copy(HERE.parent / "internal/mod/process.php", project)
        (dest / "vendor/composer").mkdir(parents=True)
        (dest / "vendor/autoload.php").write_text(r"""<?php
if (getenv('GPHP_CLI') === '1') {
    require_once dirname(__DIR__, 2).'/process.php';
}
$loader = require dirname(__DIR__, 2).'/vendor/autoload.php';
$loader->addPsr4('Composer\\Test\\', dirname(__DIR__).'/tests/Composer/Test');
return $loader;
""")
        return dest / "tests/Composer/Test"
    return dest / "tests"


def cases(path):
    suite = ET.parse(path)
    counts = Counter()
    for case in suite.iter("testcase"):
        if any(child.tag not in ("system-out", "system-err") for child in case):
            raise ValueError(f"Non-passing case: {case.attrib}")
        counts[
            case.attrib["class"], case.attrib["name"], int(case.attrib["assertions"])
        ] += 1
    if not counts:
        raise ValueError("Empty test run")
    return counts


def run(project, report, gphp, name, label, files):
    config = ET.Element("phpunit")
    if name == "composer/composer":
        config.set("bootstrap", "upstream/tests/bootstrap.php")
        ET.SubElement(
            ET.SubElement(config, "php"), "env", name="COMPOSER_TEST_SUITE", value="1"
        )
    suite = ET.SubElement(ET.SubElement(config, "testsuites"), "testsuite", name=label)
    for file in files:
        ET.SubElement(suite, "file").text = str(file.relative_to(project))
    ET.ElementTree(config).write(project / "selected.xml")
    results = []
    for engine, cmd in [
        ("php", ["php"]),
        ("gphp", [gphp, "run", "-root", ".", "-timeout", "120s"]),
    ]:
        stem = report / (label.lower().replace(" ", "-") + "-" + engine)
        with tempfile.TemporaryDirectory(dir=project) as tmp:
            scratch = "/" + Path(tmp).name if engine == "gphp" else tmp
            with stem.with_suffix(".log").open("wb") as log:
                process = subprocess.run(
                    cmd
                    + ["vendor/bin/phpunit"]
                    + (["--filter", FILTERS[label]] if label in FILTERS else [])
                    + [
                        "--configuration",
                        "selected.xml",
                        "--exclude-group",
                        "slow,legacy",
                        "--do-not-cache-result",
                        "--fail-on-risky",
                        "--fail-on-warning",
                        "--log-junit",
                        "results.xml",
                    ],
                    cwd=project,
                    env=dict(os.environ, TMPDIR=scratch, COMPOSER_HOME=scratch),
                    stdout=log,
                    stderr=subprocess.STDOUT,
                    timeout=150,
                )
            result = stem.with_suffix(".xml")
            result.unlink(missing_ok=True)
            if (project / "results.xml").exists():
                shutil.move(project / "results.xml", result)
            process.check_returncode()
            results.append(cases(result))
    native, guest = results
    if native != guest:
        raise ValueError(
            f"Case differences: {(native-guest).most_common(2)}, {(guest-native).most_common(2)}"
        )
    return sum(native.values()), sum(key[2] * n for key, n in native.items())


def main():
    os.environ.pop("GPHP_CLI", None)
    report = Path(sys.argv[1]).resolve()
    logs = report / "tools"
    (report / "tools.md").unlink(missing_ok=True)
    labels = [label for groups in SUITES.values() for label in groups]
    if sorted(labels) != sorted(BASELINE):
        sys.exit("Review tool test selections and counts")
    rows = [
        "# Upstream tool tests",
        "",
        "Each row compares PHPUnit case names, data sets and assertion counts on PHP CLI and gphp. Counts are per runtime.",
        "",
        "| Tool | Suite | Files | Tests | Assertions | Result |",
        "| --- | --- | ---: | ---: | ---: | --- |",
    ]
    failed = False
    gphp = os.environ["GPHP"]
    packages = {
        p["name"]: p
        for p in json.loads((PROJECT / "composer.lock").read_text())["packages"]
    }
    logs.mkdir(parents=True, exist_ok=True)
    for name, groups in SUITES.items():
        package = packages[name]
        with tempfile.TemporaryDirectory() as tmp:
            project = Path(tmp).resolve()
            for file in ("composer.json", "composer.lock"):
                shutil.copy(PROJECT / file, project)
            subprocess.run(
                [gphp, "mod", "download", "--locked"], cwd=project, check=True
            )
            # Composer searches parent directories when a test deletes its manifest.
            for file in ("composer.json", "composer.lock"):
                (project / file).unlink()
            root = checkout(project, package)
            for label, patterns in groups.items():
                files = sorted(p for pat in patterns.split() for p in root.glob(pat))
                link = f"[{name} {package['version']}]({package['source']['url'].removesuffix('.git')}/tree/{package['source']['reference']})"
                row = f"| {link} | {label} | {len(files)} |"
                try:
                    counts = run(project, logs, gphp, name, label, files)
                    if counts != BASELINE[label]:
                        raise ValueError(f"expected {BASELINE[label]}, got {counts}")
                    row += f" {counts[0]} | {counts[1]} | OK |"
                except (
                    ValueError,
                    subprocess.SubprocessError,
                    ET.ParseError,
                    OSError,
                ) as e:
                    print(f"{label}: {e}", file=sys.stderr)
                    row += " — | — | Failed |"
                    failed = True
                rows.append(row)
                print(row, flush=True)
                (report / "tools.md").write_text("\n".join(rows) + "\n")
    if failed:
        sys.exit("Upstream tool tests failed. See " + str(logs))


if __name__ == "__main__":
    main()
