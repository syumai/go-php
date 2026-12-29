# gphp and go-php compared with gperl

[Execution paths](architecture.md) · [Measurements](benchmarks.md#interpreter-startup-and-test-fixtures)

Reference revision [goccy/go-perl 9846956](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed).
The starting point for this review was [go-php 59c6749](https://github.com/syumai/go-php/tree/59c6749).
The right column gives a test for each proposed change. Priorities reflect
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
| Containers | [OCI](https://github.com/goccy/go-perl/blob/9846956/internal/gperl/image.go) supports several targets, base selection and tarballs | gphp currently invokes Docker for one scratch image and excludes host C modules. |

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

| Task | Acceptance check |
| --- | --- |
| Distinguish PHPUnit class files from standalone test scripts | A fixture with a failing test method cannot silently report success |
| Cap aggregate HTTP queue bytes or reject overflow | Parallel uploads beyond the budget receive a defined response and free slots |
| Reduce body encoding through PHP source | Binary payload, repeated php://input reads and request limits still pass with fewer allocations |
| Reuse writable embedded files via a private overlay | Mutations, renames, open handles and deletions cannot affect a sibling request |
| Measure the second-start image cost and FPM process count | Report startup tail latency, temporary storage and total RSS at 1, 4 and 8 workers |
| Avoid duplicate static image files across FPM siblings | Replacements and graceful reload keep isolated writes and release stale mappings |
| Cache native build artifacts by ABI, target, compiler, headers, recipe and archive | A warm build skips cc, a header edit invalidates it, and concurrent writers publish one complete artifact |
| Reuse generated extension runners without baking in a project path | Two projects share a runner while receiving distinct roots, arguments, config and extension sets |
| Detect stale vendor trees without overwriting local edits | A lockfile change yields an actionable diagnostic and preserves modified files |
| Coordinate concurrent first installs | Two clean invocations see complete autoload data, including after one process is killed |

## P2 · Compatibility and packaging

| Task | Acceptance check |
| --- | --- |
| Cache unpacked immutable distributions | Two projects share downloads without sharing writable source files |
| Expose a project dependency plan for build and run | The same lock, dev selection and extension set produce the same inventory |
| Support explicit production dependency selection on clean builds | Dev packages stay out of both archive and notices without modifying an existing vendor tree |
| Separate unchanged vendor content from application compilation | An app-only edit leaves the dependency artifact untouched and reduces rebuild time |
| Add a package inventory or dry run | Report inclusions, exclusions, bytes and reserved names before compilation |
| Detect target and libc incompatibilities earlier | Reject incompatible prebuilds before invoking the linker |
| Expand native recipes beyond UUID and LZF | Validate upstream unmodified source, licenses and PHPT fixtures in link and load |
| Check callback lifetime and native teardown under repeated requests | A native fixture with per-instance state survives cancellation and subsequent reuse |
| Integrate PHPT cases with skip and expected-output accounting | Wrong output with exit zero fails and unsupported sections are visible |
| Add machine-readable per-test results | CI can identify failing paths, durations, signals and skipped cases |
| Support streamed responses with explicit backpressure | Disconnects interrupt the producer and a late error cannot overwrite sent headers |
| Support multipart file uploads with bounded guest storage | Names and error codes match PHP and temporary files expire with the request |
| Reload read-only applications transactionally | A failed replacement leaves the old handler serving traffic |
| Add a single-platform image tarball | Load in an empty daemon and compare entry point, user and notices |
| Publish multi-platform indexes | Resolve and run amd64 and arm64 variants of the same tag |
| Inspect dynamic loader and library requirements before choosing a base | A missing shared library is diagnosed before publishing |
| Support repeatable toolchain selection | Report Go and C versions and reject a mismatched target in a fixture |
| Compare cold and warm build costs in CI | Record wall time, peak memory, archive bytes and executable size separately |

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
