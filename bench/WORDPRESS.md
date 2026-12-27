# WordPress performance

Run `make bench-wordpress` from go-php. This builds gphp and a minimal native
PHP 8.6.1 CLI, checks the PHP and WordPress archive hashes, extracts WordPress
6.9.1 and validates results before reporting timings. Use the build prerequisites
in [the benchmark guide](README.md). This target needs neither Node.js nor a
php-wasm checkout. Generated data stays under bench/.work. The published run
used an Apple M2 Pro, macOS arm64 and Go 1.27.5. No OPcache or JIT was used.

## Feature costs

[Workloads](features.php) run on the same WordPress files, configuration and
database stub in the two CLIs. Each sample starts a process, boots WordPress
once and runs seven operations in order. Each operation times a batch with
`hrtime(true)`. Checks on the last result of each batch run outside its timer.
The runner compares SHA-256 digests and iteration counts across all samples.
We alternate process order, discard a warm-up per host and report medians of
ten batch means. These are **microseconds per operation after bootstrap**.

| Operation | Batch | Native PHP | gphp |
| --- | ---: | ---: | ---: |
| Article, 20 paragraphs through the_content | 80 | 95.82 | 212.81 |
| Render 40 paragraph blocks | 20 | 364.56 | 729.63 |
| Expand 40 shortcodes with escaped attributes | 60 | 178.94 | 375.09 |
| Sanitize 20 HTML fragments with wp_kses_post | 50 | 219.85 | 484.74 |
| WP_Query search and fixture filtering | 40 | 111.68 | 215.05 |
| Dispatch a REST route and encode 20 IDs | 100 | 14.86 | 31.04 |
| Object cache set, hit, delete and miss | 100 | 0.65 | 1.25 |

Search checks the generated SQL predicate, supplies matching IDs from 1,000
in-memory posts through posts_pre_query and verifies the published results.
The REST case uses a registered test route and an initialized REST server.
Neither case measures network or database latency. Timings include PHP loop
and callback overhead. The object cache batch is particularly short.

| Whole-suite metric | Native PHP | gphp |
| --- | ---: | ---: |
| Process wall time, median / p90 | 146.11 / 147.29 ms | 330.58 / 335.97 ms |
| Bootstrap from script start, median / p90 | 94.09 / 96.23 ms | 217.39 / 223.17 ms |
| PHP allocator peak, median | 34 MiB | 30 MiB |

The p90 is the ninth sorted observation out of ten. PHP allocator peaks
exclude Go, Wasm linear memory reservations and other process allocations.
The CLI comparison uses host files on both sides. Bootstrap alone accounts
for most of gphp's elapsed time here. [Raw samples and digests](results/wordpress/features.json).

## Runtime tuning with page caching disabled

This comparison isolates the interpreter changes from HTML caching. The
baseline was [62650b1](https://github.com/syumai/go-php/commit/62650b1).
Both versions ran PHP 8.6.1 and WordPress 6.9.1 with the same WASI binary.
The generator selects Go implementations for three hot arm64 chunks on
Go 1.27+, recycles cleared function tables and exposes immutable file
metadata. The host indexes prepared files, transfers owned buffers to the
mount and writes Eval input directly into the guest allocation.

| Operation | Before ms | After ms | Go MB/op before | Go MB/op after |
| --- | ---: | ---: | ---: | ---: |
| Prepare filesystem | 75.86 | 71.64 | 131.35 | 68.67 |
| Render pinned article, Image | 136.20 | 130.27 | 2.13 | 1.31 |
| Home | 168.02 | 157.91 | 3.01 | 1.88 |
| Article | 174.14 | 158.80 | 3.18 | 2.02 |
| REST post list | 147.60 | 134.18 | 2.18 | 1.36 |
| Dashboard | 192.68 | 175.08 | 3.44 | 2.21 |
| Block editor | 264.39 | 255.68 | 7.58 | 5.03 |

Medians of five interleaved runs on Apple M2 Pro, macOS arm64, Go 1.27.5
and GOMAXPROCS=2. The first two rows use four operations per sample and
the public WordPress fixture. The remaining rows use three requests per
sample against a separate installed WordPress site, a local MariaDB socket
and the default theme. Each request starts a fresh interpreter. The admin
routes use a logged-in cookie obtained outside the timer. Each response is
checked for HTTP 200 and expected content. Measurements include Go HTTP
handling and SQL execution and exclude browser rendering, network transit
and serverless startup. Go allocation volume excludes mapped Wasm memory.
The short timing samples vary, especially for the editor. The allocation
reductions were more consistent. The arm64 test binary grew by about 215 KiB
when selecting the three Go implementations.

[Before samples](results/wordpress/runtime/before.txt) and
[after samples](results/wordpress/runtime/after.txt). To reproduce the
public rows after preparing the fixture with `make bench-wordpress`, run

```sh
GOMAXPROCS=2 go test ./bench -run '^$' -bench 'BenchmarkWordPress/(Image|Prepare)$' -benchmem -benchtime=4x -count=5
```

## Reusing the application tree

[Go benchmarks](wordpress_test.go) boot a fresh interpreter and render the
same 20-paragraph post each time. Every response must match a pinned digest.
Disk uses a writable host directory. Copy walks that directory and copies
the files into a new in-memory tree per request. Image copies it once and
shares only the immutable files. All modes execute WordPress again.

| Mode | ms/op | Go MB/op | allocs/op | requests/s |
| --- | ---: | ---: | ---: | ---: |
| Disk | 222.93 | 3.23 | 51,204 | 4.49 |
| Copy | 225.76 | 133.44 | 93,619 | 4.43 |
| Image | 137.97 | 2.10 | 33,609 | 7.25 |
| Image, two workers | 72.96 | 2.10 | 33,610 | 13.71 |

Image reduced serial time by 38.9% and Go allocation volume by 98.4%
relative to Copy. Preparing the directory separately took 68.60 ms and
allocated 131.34 MB once. The snapshot retains the tree while in use.
Use a writable mount when the application needs to change files.

Each row is the median of five runs of six operations with GOMAXPROCS=2.
Request benchmarks warm up once per run. Parallel ms/op is elapsed time
divided by completed requests, **not individual latency**. MB/op counts
cumulative Go allocations in decimal MB, excluding resident memory and
non-Go allocations. The [native CLI control](results/wordpress/direct.txt)
renders the same post from disk in 100.18 ms including process startup.
[Go samples](results/wordpress/mounts.txt) include the preparation benchmark.

## SQLite application check

We also tested a separate Next.js sample's Go handler using httptest, a
fresh seeded in-memory SQLite database per run and a two-request concurrency
limit. This serial check includes authorization on admin routes, PHP execution,
Go database callbacks and response generation. It excludes Next.js, network
transport and deployment startup. The sample supports a limited posts schema.
It uses the WordPress editor and wp_insert_post on a custom admin page.

| Handler | Before ms | After ms | Reduction | Go MB/op before → after |
| --- | ---: | ---: | ---: | ---: |
| Index | 185.90 | 132.61 | 28.7% | 45.41 → 1.16 |
| Article | 184.79 | 136.15 | 26.3% | 45.51 → 1.17 |
| Missing post | 183.91 | 129.48 | 29.6% | 45.40 → 1.15 |
| Editor | 210.82 | 146.05 | 30.7% | 50.93 → 1.91 |
| Publish | 200.96 | 138.25 | 31.2% | 48.98 → 1.16 |

The old stream wrapper fetched source files through JSON callbacks. The
new handler shares a prepared image and uses PHP file operations. Both
preload the archive during warm-up. Each cell is the median of five runs
of three timed requests. Each publish run verifies committed rows after
timing. This application is private. The public benchmark target reproduces
the feature and filesystem comparisons above.
