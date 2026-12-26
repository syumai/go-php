# PHP runtime comparison

The [go-python benchmarks](https://github.com/goccy/go-python/tree/main/bench)
use identical programs to compare interpreters. Here the interpreter itself
is PHP 8.6.1 in all three columns. We vary the host and measure a complete
request with and without process startup.

## Reproduce

Place [php-wasm](https://github.com/syumai/php-wasm) and
[go-php](https://github.com/syumai/go-php) side by side with their original
directory names. Run these commands in the go-php checkout.

```sh
make bench-compare
cd bench
(cd .work && shasum -a 256 -c ../results/inputs.sha256)
benchstat .work/native.txt .work/go.txt .work/wasi.txt
benchstat .work/direct.txt
```

Requirements include a C compiler and PHP build prerequisites, Go 1.25+,
Node.js 22+, Python 3.9+, Make, curl and tar with xz support. To install
[benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat), run
`go install golang.org/x/perf/cmd/benchstat@latest`. The comparison itself
runs without benchstat. Set JOBS to change the native build parallelism.
The first build may take several minutes. Results, downloads and binaries
stay under `.work/`. The [published measurements](results/) remain untouched.

[run.sh](run.sh) verifies the PHP source archive, builds the native CLI
and static Embed SAPI, and builds both Go executables with cgo disabled.
It uses the sibling project's WASI reactor and [C embedding entry point](https://github.com/syumai/php-wasm/blob/main/document.c).
For a native build with the same flags, PHP_BUILD may point to its absolute
source directory. No installed PHP or Composer is needed.

## Inputs and checks

[prepare.py](prepare.py) pins upstream downloads by SHA-256. The generated
PHP documents are identical across hosts. See [input digests](results/inputs.sha256).
[compare.py](compare.py) rotates the order of the three hosts for ten samples
per case. It checks the expected output of every invocation, including warm-up.
The samples are written in Go benchmark format with nanoseconds per operation.

| Case | Work in one document | Embedded requests per timed sample |
| --- | --- | ---: |
| Echo | Print 42 | 20 |
| Loop | Sum 0 through 199,999 in PHP | 10 |
| Fib | Compute Fibonacci(28) recursively | 2 |
| Markdown | [Parsedown 1.8.0](https://github.com/erusev/parsedown/tree/1.8.0) renders 100 Markdown sections and hashes the HTML | 6 |
| Semver | [Composer Semver 3.4.4](https://github.com/composer/semver/tree/3.4.4) filters 200 versions against `^1.0 \|\| ^2.0` | 6 |
| WordPress | [WordPress 6.9.1](https://wordpress.org/wordpress-6.9.1.tar.gz) boots core, constructs a WP_Post, filters 20 paragraphs and hashes the rendered fragment | 1 |

The [WordPress fixture](wordpress.php) uses a read-only stream wrapper.
During preparation, native PHP traces the included files. Only those sources
are packed into the measured 13,063,457-byte document. Parsing the document,
decoding includes, running wp-settings.php and applying the_content filters
are all timed. A database stub and fixed options isolate core work. The test
excludes SQL, themes, HTTP, admin screens and Go callbacks. Semver uses the
library directly and excludes dependency installation and network access.

## Timing boundaries

- **CLI** measures wall time in Python from process creation through exit.
  Every sample sends the document on stdin and collects stdout and stderr.
  The commands use native `php -n`, the stripped `gphp run -` command and Node.js
  running the WASI module. Node startup and WebAssembly compilation are included.
- **Embedded** starts one worker per sample. Each loads the document and
  completes one untimed request. A monotonic clock then times a batch of
  fresh requests in that process, including writing the small result to stdout.
  [Native](native/worker.c) initializes and shuts down PHP Embed on every
  request. [Go](worker.go) reuses the Runtime and decompressed initial image.
  [Node](worker.mjs) reuses the compiled WebAssembly module. Each Go and
  WASI request creates a new interpreter instance.
- **Native files** is a separate [CLI control](native/files.py). PHP reads
  WordPress files directly from disk with the same database stub, article
  and output digest. The median excludes one initial run. This indicates how
  much the shared single-document packaging affects comparison with a typical
  native installation. There is no PHP-FPM pool or persistent opcode cache.

## Published environment

Apple M2 Pro (12 cores, 16 GiB), macOS 27.3.1 arm64, Apple Clang 21.0.0,
Go 1.27.5, Node.js 26.15.1 and PHP 8.6.1. The native build enables ctype
and tokenizer, uses the default -O2, disables PCRE JIT and OPcache JIT, and
loads no php.ini. The CLI has OPcache disabled. These are single-machine
latency measurements. They do not predict concurrent server throughput.

The main README uses the [gphp samples](results/gphp/). Run
`benchstat results/gphp/native.txt results/gphp/go.txt results/gphp/wasi.txt`
to compare them. The earlier [first](results/) and [repeat](results/repeat/)
runs used the retired document CLI with the same input hashes.
The harness verifies the PHP version in each worker before
timing. The [PHP 8.5.0 results](https://github.com/syumai/go-php/tree/1f06086/bench/results)
remain available for historical comparisons.
