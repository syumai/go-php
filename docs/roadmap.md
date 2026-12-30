# gphp and go-php compared with gperl

[Execution paths](architecture.md) · [Measurements](benchmarks.md#interpreter-startup-and-test-fixtures)

Reference revision [goccy/go-perl 9846956](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed).
The starting point for this review was [go-php 59c6749](https://github.com/syumai/go-php/tree/59c6749).
The comparison table describes the starting point. The P1 and P2 tables track implementation and remaining limits. Priorities reflect
cost per request, isolation, reproducibility and developer effort. Some
items address PHP-specific risks discovered while comparing the two systems.

| Area | gperl reference | gphp implications |
| --- | --- | --- |
| Launch | [CLI](https://github.com/goccy/go-perl/tree/9846956/internal/gperl) separates project startup, Perl switches and interpreter reentry | PHP already has inline, stdin and project modes. Child PHP commands need a separate capability design. |
| Runtime | [Snapshots](https://github.com/goccy/go-perl/blob/9846956/internal/snapshot.go) and [cloning](https://github.com/goccy/go-perl/blob/9846956/internal/clone.go) amortize interpreter startup | PHP request initialization owns request state. Sharing static data is a smaller safe boundary. |
| Dependencies | [CPAN](https://github.com/goccy/go-perl/tree/9846956/internal/mod) shares distributions, target builds and merged libraries | Composer expects a project-relative vendor tree. Cache immutable inputs and preserve the project's autoload rules. |
| Packaging | [Build](https://github.com/goccy/go-perl/blob/9846956/internal/gperl/build.go) generates dependency packages separately from application source | gphp repacks vendor with the app. Writable embedded mounts recreate the entire tree per interpreter. |
| Native code | [XS](https://github.com/goccy/go-perl/tree/9846956/xs) handles ABI, target, symbol visibility and per-instance state | gphp checks ABI and target, scopes symbols and borrows PHP memory. Source recipes and build reuse are limited. |
| Tests | [Harness](https://github.com/goccy/go-perl/blob/9846956/internal/gperl/test.go) supports subprocesses, in-process execution and TAP | gphp judges standalone script exits. A PHPUnit class declaration alone can succeed without running any tests. |
| Services | [PSGI](https://github.com/goccy/go-perl/blob/9846956/internal/psgi/server.go) leases preloaded workers | PHP needs fresh requests. Bound execution and share immutable data. FPM separately provides process supervision. |
| Containers | [OCI](https://github.com/goccy/go-perl/blob/9846956/internal/gperl/image.go) supports several targets, base selection and tarballs | gphp invoked Docker for one scratch image and excludes host C modules. |

## Completed in this review

- [x] Separate project resolution from command dispatch and dependency installation.
- [x] Separate ZIP selection and validation from generated Go build logic.
- [x] Propagate cancellation through archive traversal, native compilation, Go and Docker.
- [x] Pass explicit extension factories into the execution plan and remove shared app registration state.
- [x] Reuse a bounded, verified downloader for Composer and native package sources.
- [x] Cache PECL and PIE sources by digest, reject corrupt entries and include them in cache cleanup.
- [x] Share static guest data on repeated starts with a private fallback and host opt-out.
- [x] Exercise independent writes to mapped pages on macOS and Linux.
- [x] Expose interpreter memory limits in the library, CLI and compiled applications.
- [x] Limit HTTP interpreter concurrency and cancel queued work on disconnect.
- [x] Release normal HTTP slots before buffered writes and retain early FastCGI slots until shutdown.
- [x] Make immutable mounts selectable in HTTP and FastCGI image builds.
- [x] Reuse one optional read-only application snapshot across test interpreters.
- [x] Filter source and compiled suites by relative path and reject empty selections.
- [x] Support cooperative per-script test deadlines.
- [x] Bound queued test output by the scheduling window and preserve discovery order.
- [x] Compare short requests, WordPress serial and concurrent work, and packaged test fixtures.
- [x] Isolate tests in optional child processes and terminate timed-out scripts before continuing.
- [x] Cap captured test streams, including child and shutdown output, and show truncation.

## P1 · Isolation and repeated work

| Task | Implementation and limits |
| --- | --- |
| Distinguish PHPUnit class files from standalone test scripts | Use `test -phpunit` for the project runner. Standalone scripts are checked for TestCase subclasses on normal return. |
| Cap aggregate HTTP queue bytes or reject overflow | HTTP and FPM admit twice the configured workers including uploads. Overflow returns 503. Library users must set Workers. |
| Reduce body encoding through PHP source | Default requests pass bytes through stdin. An explicit stdin retains the encoded fallback. Binary and repeated reads are tested. |
| Reuse writable embedded files via a private overlay | A private file tree detaches modified bytes. Tests cover handles, rename, deletion and sibling isolation. |
| Measure the second-start image cost and FPM process count | [Batch latency and RSS](benchmarks.md#fpm-and-packaging) cover 1, 4 and 8 workers. File sizes follow the runtime image size. |
| Avoid duplicate static image files across FPM siblings | `-pool-image` uses one inherited file and a private copy per request. Respawn and graceful reload are tested. |
| Cache native build artifacts by ABI, target, compiler, headers, recipe and archive | Pinned recipes cache objects by tool and SDK inputs. An ABI probe still runs. The key includes preprocessed php.h and its system headers. Changes to other system dependencies may need manual cleanup. |
| Reuse generated extension runners without baking in a project path | Generated runners reuse Go build outputs. Paths, arguments and configuration travel separately per invocation. |
| Detect stale vendor trees without overwriting local edits | Managed installs fingerprint manifest and lock. Unmanaged vendor trees are preserved without freshness checks. |
| Coordinate concurrent first installs | A directory lock serializes first installs. Two simultaneous runs succeeded. A subprocess test verifies lock recovery after killing the holder. |

## P2 · Compatibility and packaging

| Task | Implementation and limits |
| --- | --- |
| Cache unpacked immutable distributions | Extracted distributions are copied into each destination. Edits stay local to that project. |
| Expose a project dependency plan for build and run | `-plan` prints locked dependencies and extensions before installation. Run and build produced identical plans for league/csv. |
| Support explicit production dependency selection on clean builds | `-no-dev` stages a production tree. A Laravel build omitted Testbench and preserved the original vendor directory. |
| Separate unchanged vendor content from application compilation | Compressed vendor entries are reused by path and content digest. The packer still reads every input. |
| Add a package inventory or dry run | `build -list` reports archive entries, bytes and exclusions before Go compilation. Dependency preparation can write to disk. |
| Detect target and libc incompatibilities earlier | The C preprocessor checks platform and distinguishes libSystem, glibc, uClibc and Bionic. A musl compiler triple identifies musl. Unknown Linux targets fail closed. |
| Expand native recipes beyond UUID and LZF | PECL Base58 1.0.2 builds from original sources. Both upstream encode and decode PHPT cases pass in both modes. |
| Check callback lifetime and native teardown under repeated requests | A cancelled interpreter is followed by a fresh by-reference call in link and load. Native globals still belong to the host process. |
| Integrate PHPT cases with skip and expected-output accounting | The runner checks EXPECT, EXPECTF and EXPECTREGEX. Unknown sections fail explicitly. |
| Add machine-readable per-test results | `test -json` emits one record per file with status, duration, exit code and child signal when available. |
| Support streamed responses with explicit backpressure | HTTP streaming blocks on the client writer. Headers commit once. FastCGI retains its separate completion path. |
| Support multipart file uploads with bounded guest storage | Scalar and array uploads use guest temporary files. Nested fields are supported. The default runtime registers uploads at startup. |
| Reload read-only applications transactionally | SIGHUP validates the entry script and swaps read-only HTTP snapshots. Included files can still fail at runtime. |
| Add a single-platform image tarball | A saved Docker archive loaded and ran after removing the local tag. |
| Publish multi-platform indexes | Docker built and ran both variants locally. Registry publication with `-push` requires a destination and credentials. |
| Inspect dynamic loader and library requirements before choosing a base | The scratch builder rejects ELF interpreters and dynamic dependencies. Native extensions remain excluded. |
| Support repeatable toolchain selection | `toolchain` reports Go, CC, target and ABI. A test rejects foreign GOARCH before probing CC. |
| Compare cold and warm build costs in CI | The full compatibility job runs the cold and warm packaging benchmark. Peak RSS is a child high-water mark. |

## Follow-up queue

Work from the first open item. Keep a regression test with each fix and
record the verification here. Run `make test` and the relevant integration
suite before marking an item complete. A blocked item stays open.

- [x] Match EXPECTF and EXPECTREGEX with guest PCRE. Cover malformed expressions and exit(0).
- [x] Handle nested upload keys, mixed named and numeric indices, and depth limits in phphttp.
- [x] Apply runtime INI values and resolve PHPT magic paths. Exercise 57 complete php-src files in source and compiled modes with `make test-extensions`.
- [x] Run PHPT CLEAN on ordinary success and failure. Cover skipped tests, early exit and cleanup errors with writable fixtures.
- [x] Separate SKIPIF state from FILE. Check ENV against php-src getenv.phpt and preserve CRLF in a binary STDIN fixture.
- [x] Mount FILE bytes privately over the sibling .php path. Source and compiled runs passed 58 complete fixtures including copy_basic.phpt. Directory listings still reflect the backing root.
- [x] Register host-supplied upload bodies with the default PHP SAPI. HTTP and FastCGI checks cover binary files, one-time moves, ordinary file rejection and cleanup. The separate extension SDK retains its temporary stream fallback.
  - Verified binary nested uploads, normal file rejection and next-request cleanup on three FastCGI transports after removing inherited host TMPDIR. make test and make test-fcgi passed.
  - A live POST returned the same bytes on PHP CLI server, gphp HTTP and FastCGI. PHP reported true, true, false for is_uploaded_file and two move attempts. Both gphp servers returned false three times. A host-only registration API requires a runtime release from php-wasm and phpwasm2go.
- [x] Check Linux libc and SDK headers with compiler fixtures. make test and scripts/test-native-packages.sh passed on macOS in link and load modes.
- [x] Build original PECL stem 1.5.1 and Snowball Porter sources. The package adapter supports PHP 5 string lengths and php_strtolower. make test and scripts/test-native-packages.sh verified both modes and embedded notices.
- [x] Recover from short pool reads. make test and make test-fcgi passed. See [master startup and private memory](benchmarks.md) for 1, 4 and 8 workers.
- [x] Recheck compatibility and public installation on macOS arm64 with Go 1.27.5 and PHP 8.6.1.
  - `make compatibility` at 641896c passed 75 Packagist operations in source and standalone modes. All 12 Composer and Semver suites matched across 71 files, 3,514 tests and 9,347 assertions per runtime.
  - The separate upstream comparison matched all 13 packages (10,198 tests and 24,242 assertions per runtime), 75 library operations and 11 command checks. Both runtimes reported 9 skips, 6 risky tests, 27 PHPUnit deprecations and 5 notices. These counts overlap the Packagist checks.
  - Native link and load passed for Base58, LZF, UUID and Stem. Six bundled PECL modules passed together. The original Stem source emits a pointer signedness warning with Clang.
  - After the server TMPDIR fix, make test, make test-fcgi and make test-extensions passed. All 14 phphttp tests passed uncached. A default proxy install initially returned bf1d080. A fresh `GOPROXY=direct go install github.com/syumai/go-php/cmd/gphp@latest` resolved dcdd524, printed PHP 8.6.1, evaluated arithmetic and passed all three FastCGI transports.

## Signed runtime verification

With phpwasm2go v0.3.1 on macOS arm64, the release bridge and 654 runtime
files matched the locally generated build. HTTP source and standalone
servers each handled 20 requests at concurrency four. FastCGI and FPM
checks passed, including worker replacement.

The same run matched PHP CLI counts for 13 upstream packages with 10,198
tests and 24,239 assertions per runtime. Both reported 10 skips, 6 risky
tests, 27 PHPUnit deprecations and 5 notices. The 12 Composer and Semver
suites matched on 3,514 tests. All 75 Packagist operations and 58 selected
PHPT files passed from source and standalone binaries.

## Design decisions before further work

- A snapshot after PHP module initialization needs an explicit boundary
  before request startup. Verify random state, environment, WASI handles,
  extension globals and shutdown hooks before considering a deeper clone.
- PHP applications rely on Composer's ordered autoloader. Flattening vendor
  directories like a Perl library search path could change class resolution.
- Perl reentry, fork and descriptor inheritance grant host capabilities.
  Keep process creation explicit and test denial as well as opt-in behavior.
- Keep a conservative default test parallelism until per-worker memory
  and writable fixture contention have been measured.
- A native build script executes on the host. Additional package recipes
  need an explicit trust policy even when their ZIP digest is pinned.
