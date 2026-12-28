# Benchmarks

[WordPress benchmarks](../bench/WORDPRESS.md) cover seven core features,
native PHP, filesystem modes, concurrent throughput and HTTP handlers.
In an [uncached WordPress comparison](../bench/WORDPRESS.md#runtime-tuning-with-page-caching-disabled),
the dashboard took 175 ms instead of 193 ms and allocated 2.21 MB on the Go heap
per request, down from 3.44 MB. Sharing an immutable tree reduced boot and render time from
225.76 to 137.97 ms compared with copying files per request. Run
`make bench-wordpress` for the public suite.

All three hosts run the **same PHP 8.6.1 documents**. The tables show median
wall time over ten samples on an Apple M2 Pro (macOS 27.3.1 arm64, Go 1.27.5,
Node.js 26.15.1). Each run checks its output. See the [benchmark suite](../bench)
and [raw benchstat samples](../bench/results/gphp).

## Embedded requests

Each worker loads the source and runs one warm-up request before timing.
Each timed request gets a fresh interpreter. Native PHP uses the Embed SAPI,
go-php reuses the initial image, and Node.js reuses the compiled WASI module.

| Workload | Native PHP | go-php | php-wasm (Node.js) |
| --- | ---: | ---: | ---: |
| `<?= 42 ?>` | 1.412 ms | 1.245 ms | 4.194 ms |
| Loop, 200,000 iterations | 2.086 ms | 4.004 ms | 6.730 ms |
| Recursive Fibonacci(28) | 13.075 ms | 39.830 ms | 42.979 ms |
| Parsedown 1.8.0, 100 sections | 4.067 ms | 5.877 ms | 10.738 ms |
| Composer Semver 3.4.4, 200 versions | 3.870 ms | 6.222 ms | 11.029 ms |
| WordPress 6.9.1, boot and render one post | 107.646 ms | 204.136 ms | 174.101 ms |

## Command-line execution

Each sample launches a process, pipes the source to stdin and waits for exit.
The commands are `php -n` and `gphp run -`. The WASI column includes Node.js
startup and WebAssembly compilation.

| Workload | Native PHP | gphp | php-wasm (Node.js) |
| --- | ---: | ---: | ---: |
| `<?= 42 ?>` | 5.618 ms | 17.154 ms | 77.277 ms |
| Loop, 200,000 iterations | 6.497 ms | 19.754 ms | 82.360 ms |
| Recursive Fibonacci(28) | 17.579 ms | 56.278 ms | 141.484 ms |
| Parsedown 1.8.0, 100 sections | 8.546 ms | 22.669 ms | 145.855 ms |
| Composer Semver 3.4.4, 200 versions | 9.024 ms | 23.520 ms | 150.388 ms |
| WordPress 6.9.1, boot and render one post | 178.336 ms | 286.843 ms | 411.530 ms |

The WordPress case loads wp-settings.php, creates a WP_Post and applies
the_content filters to 20 paragraphs. It excludes SQL and HTTP. The common
fixture packs the PHP files into a 13.06 MB document to run on all three
hosts. In a separate [native CLI control](../bench/native/files.py), loading the
files directly from disk took **100.814 ms** for the same rendered output.

Run `make bench-compare` with sibling go-php and php-wasm checkouts to
build native PHP from the pinned source and repeat both comparisons.

## Go heap allocations

The [Go-only benchmark](../bench_test.go) uses shorter workloads for allocation
tracking. These PHP 8.5.0 measurements exclude memory mapped for the guest.

| Workload | Go heap allocated per request |
| --- | ---: |
| `<?= 42 ?>` | 67.74 KiB |
| Loop, 10,000 iterations | 67.81 KiB |
| Recursive Fibonacci(18) | 67.82 KiB |
| Echo 42 after a 1 MiB comment | 1.074 MiB |

## gphp build and startup (PHP 8.6.1)

The CLI with ICU, GMP, FreeType, Argon2 and the other extensions listed
above takes **15.512 s** to build with a fresh Go cache on an Apple M2 Pro
(Go 1.27.5, darwin/arm64, CGO_ENABLED=0). An unchanged rebuild takes 112 ms.
The default binary is 105,700,914 bytes and the stripped binary is 74,772,706
bytes. The stripped command takes 56.878 ms to start, print 42 and exit.
These are medians of three builds and 30 launches. [Raw measurements](../benchmarks/gphp-8.6.1-intl-gmp.txt)
exclude the PHP to Wasm and Wasm to Go translation steps.

## Earlier resource footprint measurements (PHP 8.5.0)

Compared with [1950499](https://github.com/syumai/go-php/tree/1950499),
the loader allocates the initial image at its final size and the request
encoder writes the PHP prefix directly into the protobuf buffer.

| Metric | Before | After |
| --- | ---: | ---: |
| First echo request, Go heap allocated | 6.83 MB | 2.93 MB |
| 1 MiB comment, Go heap allocated per request | 2.082 MiB | 1.074 MiB |
| 1 MiB comment, time per request | 2.922 ms | 2.863 ms |
| CLI startup through exit | 14.95 ms | 14.62 ms |
| Cold CLI build | 5.665 s | 5.656 s |
| Unchanged rebuild | 75 ms | 76 ms |
| Default CLI binary | 24,839,874 B | 24,856,386 B |
| CLI with `-ldflags="-s -w"` | 16,401,634 B | 16,418,146 B |

The large document used 48.4% fewer Go heap bytes and ran 2.0% faster
(benchstat, p=0.019). The three small workloads showed no significant timing
change. The stripped CLI grew by 16,512 bytes. See the
[earlier build and size optimizations](../benchmarks/history.md).

## Reproduce the Go allocation and build measurements

```sh
make bench                # First request and ten timed samples per workload
make build
python3 scripts/bench-startup.py
make bench-build
benchstat benchmarks/before.txt benchmarks/after.txt
```

The [before](../benchmarks/before.txt) and [after](../benchmarks/after.txt)
samples use the same benchmark file with `-benchtime=250ms -count=10`.
Copy bench_test.go into the older checkout to repeat the baseline.
The first-request figures are medians of three fresh test processes running
`CGO_ENABLED=0 go test -count=1 -run '^TestRunFootprint$' -v .`.
CLI times include launching the stripped executable, piping `<?= 42 ?>`
through stdin and waiting for exit (median of 30 runs per version).

The historical CLI measurements used the retired document command.
Current scripts build and run `gphp`.

The [build results](../benchmarks/build.txt) are medians of three trials per
checkout, alternating order. Each cold build uses a new GOCACHE and
`go build -buildvcs=false`, including the standard library. PHP compilation
and code generation are excluded. Both Python scripts accept two checkout
paths for side-by-side runs. Build the stripped CLI in each before timing startup.
