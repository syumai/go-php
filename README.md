# go-php

[![Go Reference](https://pkg.go.dev/badge/github.com/syumai/go-php.svg)](https://pkg.go.dev/github.com/syumai/go-php)

**Embed PHP 8.6 in a Go program and ship a single binary.**

[php-wasm](https://github.com/syumai/php-wasm/tree/91ccf13) builds the PHP 8.6.1
C sources for WASI with Wasmify. [wasm2go](https://github.com/goccy/wasm2go/tree/v0.9.1)
translates the interpreter into Go packages. This module includes the generated
code and initial memory image. The core package runs without cgo, a PHP installation
or a WebAssembly runtime.

## Highlights

- Render mixed HTML and PHP documents or execute PHP scripts from Go.
- Run concurrent requests with independent interpreter state.
- Cancel a running script with a Go context.
- Capture binary output and diagnostics separately.

## Installation

Requires Go 1.25 or later. Go 1.27.5 is recommended for faster builds.

```sh
go get github.com/syumai/go-php
```

## Go library

### Evaluate PHP

Like [go-perl](https://github.com/goccy/go-perl) and
[go-python](https://github.com/goccy/go-python), go-php gives each interpreter
its own state. Create one with `php.New(php.Config{})` and call `Close()` when
you finish. Variables, functions, classes and files survive across evaluations.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    php "github.com/syumai/go-php"
)

func main() {
    p, err := php.New(php.Config{})
    if err != nil {
        log.Fatal(err)
    }
    defer p.Close()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    for _, code := range []string{`$n = 40;`, `echo $n + 2;`} {
        r, err := p.Eval(ctx, code)
        if err != nil {
            log.Print(err)
            return
        }
        if r.Error != nil {
            log.Print(r.Error)
            return
        }
        fmt.Print(r.Stdout)
    }
    // Output: 42
}
```

Eval takes PHP statements without an opening tag. It captures the output of
that evaluation in `Result.Stdout` and `Result.Stderr`. For mixed PHP and HTML
in memory, use `p.Eval(ctx, "?>"+document)`. Use RunFile for PHP files.

### Run an application directory

```go
p, err := php.New(php.Config{
    Root: "examples/shop",
    Env: []string{"APP_ENV=development"},
    Stdout: os.Stdout,
    Stderr: os.Stderr,
})
if err != nil {
    return err
}
defer p.Close()
return p.RunFile(ctx, "public/index.php", []string{"Ada"}) // Hello, Ada!
```

RunFile shares state with Eval and writes output to the configured streams.
It sets `$argv` and `$argc` and executes the script with `require`. Namespaces,
strict types, relative includes, `__DIR__` and Composer autoloading work across
files. An uncaught PHP exception returns a `*php.PHPError`.

Root exposes a **writable** host directory. For an embedded application, use
FS to copy a tree into private, writable storage when creating the interpreter.

```go
//go:embed all:examples/shop
var project embed.FS

func openShop() (*php.PHP, error) {
    files, err := fs.Sub(project, "examples/shop")
    if err != nil {
        return nil, err
    }
    return php.New(php.Config{FS: files, Stdout: os.Stdout, Stderr: os.Stderr})
}
```

### Serve a front controller with net/http

`phphttp.Handler` accepts a configuration and starts a new interpreter for
every HTTP request. Concurrent requests share no PHP globals. This is also
the request adapter used by `gphp http`.

```go
cfg := php.Config{Root: "examples/shop"}
handler := phphttp.Handler(cfg, "public/index.php")
return http.ListenAndServe("127.0.0.1:8080", handler)
```

For a nested entry such as `wordpress/wp-admin/index.php`, set
`phphttp.Options{DocumentRoot: "wordpress"}` and call its Handler method.
The script sees `/wp-admin/index.php` as SCRIPT_NAME. Use Options.Setup
to bind request-local Go functions before execution.

The handler forwards query strings, URL-encoded forms, multipart text
fields, cookies and headers. Multipart files return HTTP 415.
Read raw payloads including JSON from `php://input`. Bodies larger than 2 MiB
receive HTTP 413. See [HTTP limitations](#http-and-container-builds).

### Share a read-only application across requests

```go
image, err := php.PrepareFS(ctx, os.DirFS("wordpress"))
if err != nil {
    return err
}
handler := phphttp.Handler(php.Config{Image: image}, "index.php")
```

Prepare once and share the image across interpreters. Writes to the snapshot
fail, so use this for applications with immutable code and external storage.

### Temporary files

PHP uses `/tmp` by default. If the application has no entry there, each
interpreter gets its own writable in-memory directory, including when using
a read-only image. Closing the interpreter discards these files. A file
rename across the temporary mount and the application root can fail with
EXDEV. Create a temporary file beside its destination for atomic replacement.

An existing application `tmp` entry keeps its original permissions and
storage. Set `TMPDIR` in Config.Env to choose another guest directory.
The CLI falls back to `/tmp` when the inherited TMPDIR path is missing
from the guest filesystem.

### Call Go from PHP

Bind exposes a Go function to subsequent Eval and RunFile calls.

```go
err := p.Bind("go_upper", func(ctx context.Context, args []php.Value) (php.Value, error) {
    if len(args) != 1 {
        return php.Value{}, errors.New("expected one string")
    }
    s, err := php.As[string](args[0])
    if err != nil {
        return php.Value{}, err
    }
    return php.ValueOf(strings.ToUpper(s)), nil
})
if err != nil {
    return err
}
result, err := p.Eval(ctx, `echo go_upper("hello");`)
// result.Stdout == "HELLO"
```

Each evaluation snapshots the bindings. Rebinding a name takes effect on the
next call. Use unique ASCII names that avoid PHP builtins and reserved words.
JSON-compatible values cross by copy. Go maps and structs return as PHP
objects. Callbacks should respect cancellation and must not call Eval,
RunFile or Close on their own interpreter. Callback errors become catchable
PHP RuntimeException messages. Keep sensitive details out of them.
The bridge reserves `go_call`, `/go-request` and `/go-response`.

### Internationalization and arbitrary-precision integers

PHP loads ext-intl (ICU 76.1) and ext-gmp (GNU MP 6.3.0) automatically.
Collation, normalization, grapheme boundaries, transliteration, IDN,
locale-aware formatting and GMP arithmetic work without host libraries.
Specify the locale and time zone explicitly for reproducible results.

```php
echo (new NumberFormatter('de_DE', NumberFormatter::DECIMAL))->format(1234.5);
echo gmp_strval(gmp_init('18446744073709551616') + 42);
```

The former `-collation` switch and `phpintl.EnableCollation` are deprecated.
Collator now follows ICU's locale rules. The WASI module bundles ICU data,
so updates to host locale data do not affect it.

### Status and limits

- Calls on the same interpreter are serialized. For parallel work, create an
  interpreter per task. Synchronize shared streams.
- Eval reports PHP failures in `Result.Error`. Syntax errors allow another
  evaluation. An uncaught exception, fatal error, interrupted execution or
  output overflow ends the interpreter. Further calls return `php.ErrClosed`.
- Both Eval and RunFile return an error for explicit exits. Use
  `code, exited := php.ExitCode(err)` to recognize them, including `exit(0)`.
- Close interrupts a running evaluation. On an idle interpreter it runs
  shutdown functions with a 30-second timeout and sends their output to
  Config.Stdout and Config.Stderr. Repeated calls are safe.
- Source is limited to 16 MiB and cannot contain NUL. Combined output over
  8 MiB in one evaluation returns ErrOutputLimit. Linear memory is capped
  at 256 MiB per interpreter.
- The default WASI configuration exposes no host files or environment variables.
  PHP includes filter, mbstring (without mbregex), DOM, XML, SimpleXML,
  XMLReader, XMLWriter, Phar, session, zlib, BCMath, GD with PNG and FreeType support,
  intl, GMP, PDO SQLite and OpenSSL. WASI getrusage exposes
  emulated user and system time fields only.
  Fibers, OPcache, dynamic extensions, networking and subprocesses are unavailable.
  This experimental build has not been audited for running untrusted code.

### FreeType and Argon2

The interpreter embeds FreeType 2.15.0 and libargon2 (20190702).
GD can measure and draw text with imageftbbox() and imagettftext().
Supply a font file in the guest filesystem and pass its guest path to GD.
The runtime does not bundle fonts.

PHP's password API supports PASSWORD_ARGON2I and PASSWORD_ARGON2ID.
The single-threaded WASI build processes lanes sequentially, preserving
the requested parallelism parameter in the encoded hash.

### SQLite and OpenSSL

The interpreter embeds PDO SQLite (SQLite 3.55.0) and PHP's OpenSSL
extension ([OpenSSL 3.5.10](LICENSE.openssl)). Both run without cgo or
system libraries. SQL statements, transactions and OpenSSL operations
work through the standard PHP APIs.

```php
$db = new PDO('sqlite::memory:');
$db->exec('CREATE TABLE posts (title TEXT)');
$db->prepare('INSERT INTO posts VALUES (?)')->execute(['Hello']);
echo $db->query('SELECT title FROM posts')->fetchColumn();
```

An in-memory database lives on its connection. For a file-backed database
set Config.Root to a writable directory and use a guest path such as
`sqlite:/posts.db`. See the [reopen test](extensions_test.go).
HTTP requests use separate
interpreters. This build omits PDO MySQL, SQLite WAL, loadable SQLite
extensions and TLS socket transports. Use OpenSSL for in-process operations
such as signed data and Laravel cookie encryption.

## The gphp command

Inspired by [go-perl's gperl](https://github.com/goccy/go-perl), gphp runs a
project from disk and builds a standalone executable from the same entry point.
Install the CLI and try the [sample application](examples/shop) from this checkout.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
```

```sh
gphp version
gphp run examples/shop/public/index.php Ada   # Hello, Ada!
gphp build -o hello examples/shop/public/index.php
./hello Grace                                # Hello, Grace!

gphp run -timeout 5s examples/shop/public/index.php Ada
gphp run -r 'echo PHP_VERSION, PHP_EOL;'
gphp run -r 'echo collator_create("sv_SE")->compare("Ö", "Z");'
echo '<?php echo 42;' | gphp run -
GOOS=linux GOARCH=amd64 gphp build -o hello-linux examples/shop/public/index.php
```

The nearest composer.json sets the application root. Without one, gphp uses
the script's directory, or its parent for a public/ entry point. Set
`-root ./project` to override it. The script argument is relative to your shell.
The mounted root is PHP's working directory, `/`. The CLI inherits the environment
and supports positional arguments, standard streams and integer exit codes.
Use `-timeout` to limit script execution. By default there is no deadline.

Builds use the Go toolchain and the installed gphp module version. From a
checkout, use `make gphp` or set GPHP_MODULE_DIR to the checkout's absolute path.
The executable embeds a compressed project tree including vendor/, templates
and assets. It needs no PHP, Composer, Go or source directory at runtime.
Each request expands the archive into a fresh writable memory filesystem.
Use disk mode for persistent writes.
For a read-only HTTP application, use `gphp http build -readonly` or
`gphp http run -readonly`. This snapshots files once at server startup.
Restart to pick up changes.

**Check the application root before sharing a build.** Files are recoverable
from the binary. The packager skips the output file, .git, .ssh, node_modules,
.env*, auth.json, `*.key`, `*.pem` and .gphpignore. Symlinks and special files
are rejected. Add exclusions to .gphpignore using one root-relative Go
`path.Match` pattern per line. A matching directory excludes its entire tree.
Lines starting with # are comments. For example:

```text
storage/logs
config/local.php
tests/*.json
```

### Packagist compatibility

[Package results](compatibility/RESULTS.md) cover 75 library operations
in source form and in a standalone test binary. Run `make packagist` to
check both with the current gphp source. `make compatibility` also compares
selected upstream suites and CLI tools with native PHP.
See [test scope and regression checks](compatibility/README.md).

### Composer and tests

Run these commands in the project directory. No global Composer or system
PHP installation is required.

```sh
gphp mod download --locked --no-dev
gphp get psr/log
gphp mod tidy
gphp clean -modcache
```

**Locked installs.** With composer.json and composer.lock, `gphp mod download`
and `gphp mod download --locked` use the same installer. Go fetches public
GitHub ZIPs pinned to commits and extracts them in a staging directory.
The embedded interpreter generates PSR-4, PSR-0, classmap and file autoload
maps, installed-package metadata and PHP bin launchers. The first install
fetches SHA-256-pinned ClassLoader.php, InstalledVersions.php and their MIT
license from Composer 2.11.4 for runtime compatibility. It never fetches or
runs the Composer PHAR. Subsequent installs can use the local cache.
`--no-dev` omits development packages and root development autoload rules.

The installer checks the manifest hash, required packages, PHP version and
extension presence. It assumes a trusted, already resolved lockfile. It
does not solve package constraints, check extension versions, run plugins
or scripts, or perform a security audit. Only skip a platform check with
`--ignore-platform-req=ext-name` if the application can run without it.
Move an existing unmanaged or locally edited vendor/ aside before installing.
For custom vendor paths, more complex platform constraints or an existing
Composer installation tree, use `gphp mod download --composer` to run the
pinned PHAR with scripts and plugins disabled. The same ZIP restrictions apply.

**Resolution.** `gphp get package[:version]` and `gphp mod tidy` use a
SHA-256-pinned Composer 2.11.4 PHAR under gphp to update the manifest and
lockfile, then use the locked installer. Only the resolver has a Go binding
for public Packagist metadata. Private repositories and VCS checkouts
require a separate package manager. `gphp clean -modcache` removes only
gphp's package cache. Builds use the application's existing vendor/ tree.

```sh
gphp test -root examples/shop -v -j 2
gphp test -root examples/shop -c -o shop.test
./shop.test -v
```

Test paths are relative to -root (default current directory). Pass scripts
explicitly or discover `*Test.php`, `*.test.php` and `test_*.php` in tests/.
Each file runs as a standalone script. A nonzero exit fails the test.
For a framework runner, use its PHP entry point, e.g. `gphp run vendor/bin/phpunit`
if its required extensions are available.

### HTTP and container builds

```sh
gphp http run -addr localhost:8080 examples/shop/public/index.php
# In another shell
curl 'http://localhost:8080/?name=Ada'

gphp http build -o server examples/shop/public/index.php
./server -addr localhost:8081

gphp image build -t hello:local examples/shop/public/index.php
docker run --rm hello:local Grace
gphp image build -http -t hello-web:local examples/shop/public/index.php
docker run --rm -p 8080:8080 hello-web:local
```

The experimental HTTP server routes every request to the front controller.
It maps query strings, URL-encoded forms (up to 2 MiB), cookies and request
headers to PHP and returns status, headers and output. Serve static files
separately. Multipart file parsing and response streaming are unsupported.
Image builds use Docker and a non-root scratch image for Linux amd64 or arm64.
Use -push to publish to a registry.

## Benchmarks

[WordPress benchmarks](bench/WORDPRESS.md) cover seven core features,
native PHP, filesystem modes, concurrent throughput and HTTP handlers.
In an [uncached WordPress comparison](bench/WORDPRESS.md#runtime-tuning-with-page-caching-disabled),
the dashboard took 175 ms instead of 193 ms and allocated 2.21 MB on the Go heap
per request, down from 3.44 MB. Sharing an immutable tree reduced boot and render time from
225.76 to 137.97 ms compared with copying files per request. Run
`make bench-wordpress` for the public suite.

All three hosts run the **same PHP 8.6.1 documents**. The tables show median
wall time over ten samples on an Apple M2 Pro (macOS 27.3.1 arm64, Go 1.27.5,
Node.js 26.15.1). Each run checks its output. See the [benchmark suite](bench)
and [raw benchstat samples](bench/results/gphp).

### Embedded requests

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

### Command-line execution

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
hosts. In a separate [native CLI control](bench/native/files.py), loading the
files directly from disk took **100.814 ms** for the same rendered output.

Run `make bench-compare` with sibling go-php and php-wasm checkouts to
build native PHP from the pinned source and repeat both comparisons.

### Go heap allocations

The [Go-only benchmark](bench_test.go) uses shorter workloads for allocation
tracking. These PHP 8.5.0 measurements exclude memory mapped for the guest.

| Workload | Go heap allocated per request |
| --- | ---: |
| `<?= 42 ?>` | 67.74 KiB |
| Loop, 10,000 iterations | 67.81 KiB |
| Recursive Fibonacci(18) | 67.82 KiB |
| Echo 42 after a 1 MiB comment | 1.074 MiB |

### gphp build and startup (PHP 8.6.1)

The CLI with ICU, GMP, FreeType, Argon2 and the other extensions listed
above takes **15.512 s** to build with a fresh Go cache on an Apple M2 Pro
(Go 1.27.5, darwin/arm64, CGO_ENABLED=0). An unchanged rebuild takes 112 ms.
The default binary is 105,700,914 bytes and the stripped binary is 74,772,706
bytes. The stripped command takes 56.878 ms to start, print 42 and exit.
These are medians of three builds and 30 launches. [Raw measurements](benchmarks/gphp-8.6.1-intl-gmp.txt)
exclude the PHP to Wasm and Wasm to Go translation steps.

### Earlier resource footprint measurements (PHP 8.5.0)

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
[earlier build and size optimizations](benchmarks/history.md).

### Reproduce the Go allocation and build measurements

```sh
make bench                # First request and ten timed samples per workload
make build
python3 scripts/bench-startup.py
make bench-build
benchstat benchmarks/before.txt benchmarks/after.txt
```

The [before](benchmarks/before.txt) and [after](benchmarks/after.txt)
samples use the same benchmark file with `-benchtime=250ms -count=10`.
Copy bench_test.go into the older checkout to repeat the baseline.
The first-request figures are medians of three fresh test processes running
`CGO_ENABLED=0 go test -count=1 -run '^TestRunFootprint$' -v .`.
CLI times include launching the stripped executable, piping `<?= 42 ?>`
through stdin and waiting for exit (median of 30 runs per version).

The historical CLI measurements used the retired document command.
Current scripts build and run `gphp`.

The [build results](benchmarks/build.txt) are medians of three trials per
checkout, alternating order. Each cold build uses a new GOCACHE and
`go build -buildvcs=false`, including the standard library. PHP compilation
and code generation are excluded. Both Python scripts accept two checkout
paths for side-by-side runs. Build the stripped CLI in each before timing startup.

## Build options

Use Go 1.27.5 and `go build ./cmd/gphp` for development. `make build` disables
cgo and strips debugging information and symbol tables. Go 1.25 can spend minutes
optimizing packages p5 and p10. On that compiler series, `make build` and `make test`
pass `-N -l` to these two packages alone.

[wasm2go](https://github.com/goccy/wasm2go/blob/v0.9.1/docs/large-modules.md)
precompiles large functions into assembly on amd64 and arm64.
On arm64 with Go 1.27 or newer, p3, p15 and p25 use Go for faster WordPress
execution. Smaller functions and other CPUs use Go implementations. The generated chunks
compile in six parallel chains. Use `go build -p 2 ./cmd/gphp` to limit memory use.

## Verifying provenance and regenerating the interpreter

Following [go-python](https://github.com/goccy/go-python), internal/request.go
creates one Wasmify module per PHP request. It calls php_new, php_eval and
php_close and connects context cancellation to wasm2go.Interrupt. The generator owns
internal/php.go and internal/internal/wasm2go/. The compressed initial memory
image in data.bin.gz is decompressed once and copied for each request.

```sh
make test          # Test all packages with cgo disabled
make test-gphp     # Run standalone binaries after removing the sample source copy
make vet           # Check handwritten and generated code separately
go test -race .    # Check concurrency and cancellation
make bench-build   # Three cold builds, requires Python 3
make generate      # Regenerate from a sibling php-wasm checkout
make -C ../php-wasm go  # Rebuild from PHP sources
make sync          # Import generated code and record the reactor digest
(cd ../php-wasm && shasum -a 256 -c ../go-php/php-wasi.sha256)
```

Generated goto-based control flow triggers unreachable diagnostics in go vet.
The vet target disables that check only for the generated wasm2go packages.

## Distribution and licenses

Original project code is licensed under [MIT](LICENSE). Third-party
components retain their own terms, including in generated code.

Read [DISTRIBUTION.md](DISTRIBUTION.md) before shipping. The runtime
includes GNU MP (LGPLv3 or later), libmbfl and libbcmath. Supply the
required sources, rebuild material and permissions alongside the notices.

```sh
gphp licenses > runtime-notices.txt
gphp build -root ./shop -o shop-server ./shop/public/index.php
gphp licenses -binary ./shop-server > THIRD-PARTY-NOTICES.txt
gphp licenses -strict -binary ./shop-server > checked-notices.txt
```

Use the same gphp version as the builder. The command reads Go build
information and the marked application ZIP without executing the target.
It includes interpreter notices, license and notice files in the packaged
tree, and Composer packages located via installed.json. Excluded files
and dependencies present only in composer.lock are omitted. Other versioned
Go modules use top-level notices from the local module cache. Set
`-modcache` to override its location. Missing texts and local replacements
require review. Use `-strict` to fail after printing unresolved items.

The scratch image built by `gphp image build` includes the report at
`/THIRD-PARTY-NOTICES.txt`. Older gphp archives without the marker require rebuilding. For custom
Go hosts, inspect embedded assets separately. Fonts, data, nested library
terms, container layers and custom licenses need manual review. The
report cannot decide license compatibility or satisfy relinking duties.
Library callers can read `php.DistributionFiles()` for runtime notices.

This product includes PHP software, freely available from https://www.php.net/.
See NOTICE.php.txt and the LICENSE.* files for third-party notices.

Portions of this software are copyright © 2026 The FreeType Project
(https://freetype.org). All rights reserved. This software is based in
part on the work of the FreeType Team. See the [FreeType license](LICENSE.freetype)
and the [Argon2 license](LICENSE.argon2).
