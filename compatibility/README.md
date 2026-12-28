# Packagist compatibility

Run from the go-php checkout. Use Go 1.25+, Python 3.10+, Make, a POSIX
shell, Git and network access. All targets build gphp from the working
tree and install pinned packages with its locked installer. They
do not use a global gphp, Composer or an adjacent examples checkout.

```sh
make packagist
make tool-tests
make compatibility
```

## What each target checks

- `make packagist` runs [75 package operations](RESULTS.md) without a PHP
  installation. Each operation runs in its own interpreter under `gphp test`.
  Then `gphp test -c` packages the same tests together. The runner executes
  the resulting file from a directory containing only that executable.
  Each case must report success and print its own completion marker once.
  A missing package, missing test, early exit or unexpected result fails the run.
- `make tool-tests` compares [upstream tool tests](TOOLS.md) on PHP CLI 8.6
  and gphp. It uses the local [tool lockfile](tools/composer.lock) and
  fetches upstream sources directly. No examples checkout is involved.
- `make compatibility` includes the above and requires PHP CLI 8.6 with
  [these extensions](https://github.com/syumai/go-php-examples/tree/1095a346d60f4317e87e497bfc52cf1be9b92c10/compatibility).
  It compares 160 selected upstream files across 13 packages, the 75
  operations and 11 CLI checks under PHP CLI and gphp using the same
  vendor trees. The [reviewed baseline](https://github.com/syumai/go-php-examples/blob/1095a346d60f4317e87e497bfc52cf1be9b92c10/compatibility/baseline.json)
  sets per-suite floors on tests and assertions and limits skips, risky
  tests and differences from native PHP. Failures on either runtime fail CI.

## Upstream tool tests

[tool_suites.py](tool_suites.py) installs PHPUnit 9 and the tools using
`gphp mod download --locked`. It checks out each tool at its locked Git
commit because release archives often omit tests. Both runtimes execute
the original PHPUnit tests with the same file selection and filters.
The Composer suite uses its upstream bootstrap and a local autoload
adapter. Under gphp, the adapter loads the [executable probe](../internal/mod/process.php)
used by the resolver and optional Composer installer. WASI has no shell.

The reviewed selection covers 1,205 Composer cases including install,
require, validate, update, dependency solving, package metadata, JSON,
autoloading and installed versions. The composer/semver suite contributes
2,309 cases. The two suites recorded 9,347 assertions per runtime.
The CLI integration tests separately exercise `gphp get`, `mod tidy`,
the default installer and `mod download --composer` against a real package.
Run them with `GPHP_TEST_COMPOSER=1 go test ./internal/gphp ./internal/mod`.

Coverage is partial. Composer's slow and legacy groups are excluded.
The explicit filters cover Git subprocesses for path repositories, low
PCRE backtrack limits and file permissions. Update tests focus on lock
repair and interactive input errors. Many other update cases expect
console output without the warning Composer prints when ext-curl is missing.

The runner compares the multiset of class names, test names including
data sets, and per-case assertion counts from PHPUnit JUnit XML. Empty
runs, skips, failures, risky tests, mismatches and changes to the reviewed
counts fail the check. Inspect logs and XML under `bin/compatibility/tools/`.
PHP deprecation messages may appear in those logs.

To add a tool, pin it in [tools/composer.json](tools/composer.json), run
`gphp mod tidy` there, then add the upstream paths, any bootstrap setup
and reviewed case counts to [tool_suites.py](tool_suites.py). A Go test
checks that the Composer lock matches the runtime version. Review both
runtimes before updating the counts or copying `bin/compatibility/tools.md`
to [TOOLS.md](TOOLS.md).

## Scope of the package checks

A passing row covers the named operation at the recorded version. The
standalone report measures one shared test executable, not independent
application builds. The upstream selection excludes some tests that need
network services, subprocesses or unsupported extensions. Install checks
for iconv, fileinfo and zip are skipped where indicated in run.sh.
Flysystem uses the extension-based MIME detector because finfo is unavailable.

## Reports and maintenance

[GitHub Actions](https://github.com/syumai/go-php/actions/workflows/compatibility.yml)
runs the full target on pull requests, main pushes, Mondays and manual
dispatch. The job summary shows the package tables. Download the artifact
for per-case JSON, logs, versions and upstream comparisons. Local reports
are under `bin/compatibility/`. Treat the PHP CLI comparison as execution of
third-party code and run it on an isolated machine without secrets.

To extend coverage, add a named check returning a strict boolean to
[cases.php](https://github.com/syumai/go-php-examples/blob/1095a346d60f4317e87e497bfc52cf1be9b92c10/compatibility/cases.php).
Review updated lockfiles, suite selections and coverage floors in
go-php-examples. Update the pinned revision in run.sh, the links here
and [packages.txt](packages.txt) together. Run all targets and review
the raw output before replacing RESULTS.md with the generated packagist.md.
A regular run never edits the baseline. The weekly run exercises the same
reviewed versions until the pin changes.
