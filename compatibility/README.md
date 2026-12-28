# Packagist compatibility

Run from the go-php checkout. Use Go 1.25+, Python 3.10+, Make, a POSIX
shell, Git and network access. Both targets build gphp from the working
tree and install pinned packages with its locked installer. They
do not use a global gphp, Composer or an adjacent examples checkout.

```sh
make packagist
make compatibility
```

## What each target checks

- `make packagist` runs [75 package operations](RESULTS.md) without a PHP
  installation. Each operation runs in its own interpreter under `gphp test`.
  Then `gphp test -c` packages the same tests together. The runner executes
  the resulting file from a directory containing only that executable.
  Each case must report success and print its own completion marker once.
  A missing package, missing test, early exit or unexpected result fails the run.
- `make compatibility` includes the above and requires PHP CLI 8.6 with
  [these extensions](https://github.com/syumai/go-php-examples/tree/1095a346d60f4317e87e497bfc52cf1be9b92c10/compatibility).
  It compares 160 selected upstream files across 13 packages, the 75
  operations and 11 CLI checks under PHP CLI and gphp using the same
  vendor trees. The [reviewed baseline](https://github.com/syumai/go-php-examples/blob/1095a346d60f4317e87e497bfc52cf1be9b92c10/compatibility/baseline.json)
  sets per-suite floors on tests and assertions and limits skips, risky
  tests and differences from native PHP. Failures on either runtime fail CI.

The full suite includes Composer itself as a CLI test subject. It does not
use the Composer CLI to install the dependencies.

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
and [packages.txt](packages.txt) together. Run both targets and review
the raw output before replacing RESULTS.md with the generated packagist.md.
A regular run never edits the baseline. The weekly run exercises the same
reviewed versions until the pin changes.
