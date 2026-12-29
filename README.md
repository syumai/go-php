# go-php

[![Packagist compatibility](https://github.com/syumai/go-php/actions/workflows/compatibility.yml/badge.svg?branch=main)](https://github.com/syumai/go-php/actions/workflows/compatibility.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/syumai/go-php.svg)](https://pkg.go.dev/github.com/syumai/go-php)

**Embed PHP 8.6 in Go or build a PHP application into a standalone executable.**

[php-wasm](https://github.com/syumai/php-wasm) compiles PHP 8.6.1
from C to WebAssembly with Wasmify. [wasm2go](https://github.com/goccy/wasm2go)
translates it to Go. The Go toolchain fetches the interpreter and its initial
memory image from [phpwasm2go](https://github.com/syumai/phpwasm2go).
Running your program requires neither PHP nor a Wasm runtime.

[go-perl](https://github.com/goccy/go-perl) inspired the Go API and the
design of `gphp`. Like [gperl](https://github.com/goccy/go-perl/tree/main/cmd/gperl),
`gphp` can run scripts, manage dependencies, run tests and build standalone
executables. See the [architecture walkthrough](docs/architecture.md) and
[comparison with gperl](docs/roadmap.md) for implementation details.

Add the library with `go get github.com/syumai/go-php` (Go 1.25+).

```go
package main

import (
    "context"
    "fmt"

    php "github.com/syumai/go-php"
)

func main() {
    p, err := php.New(php.Config{})
    if err != nil {
        panic(err)
    }
    defer p.Close()

    result, err := p.Eval(context.Background(), `echo 6 * 7;`)
    if err != nil {
        panic(err)
    }
    if result.Error != nil {
        panic(result.Error)
    }
    fmt.Println(result.Stdout) // 42
}
```

## Packagist compatibility

[Package results](compatibility/RESULTS.md) show **75 of 75 library operations**
passing under both `gphp test` and its standalone test executable.
The [native PHP comparison](https://github.com/syumai/go-php-examples/blob/main/compatibility/RESULTS.md)
covers 160 upstream test files from 13 packages. Both runtimes reported
10,198 tests, 24,239 assertions, 10 skips and 6 risky tests, with no failures
or errors. All 11 CLI checks passed. The [test plan](compatibility) lists the
pinned versions and operations covered.

[Upstream tool tests](compatibility/TOOLS.md) compare 1,205 selected Composer
tests and 2,309 composer/semver tests on PHP CLI and gphp. Run
`make tool-tests` to check the same cases locally.

## Highlights

- **Pure Go.** Build with `CGO_ENABLED=0`. Use `GOOS` and `GOARCH` to cross-compile.
- **Built-in extensions.** SQLite3, PDO SQLite, OpenSSL, intl, GMP, GD with FreeType,
  Argon2, DOM, XML, mbstring, iconv, fileinfo, ZIP and BCMath are included. The interpreter cannot
  load native PHP extensions at runtime.
- **Go and PHP calls.** Invoke named functions and static methods with
  `Call` and expose Go callbacks to PHP with `Bind`.
- **HTTP and FastCGI applications.** [phphttp](phphttp) serves front controllers with
  `net/http`. Keep PHP files, templates and vendor/ in their usual locations.
- **Independent interpreters.** State persists across evaluations on one
  interpreter. Create separate interpreters for concurrent requests and
  share an immutable application image with `PrepareFS`.
- **Explicit host access.** The library starts without host files or
  environment variables. Mount a directory or an `fs.FS` through `Config`.
  Networking, subprocesses and fibers are unavailable to PHP. Use trusted
  code and review the [runtime limits](docs/library.md#status-and-limits).
- **Cancellation.** Pass a context to interrupt execution, including loops
  in PHP. Create a new interpreter after interruption.
- **Go-style tooling.** [gphp](cmd/gphp) installs locked packages, runs
  tests, builds executables and packages server images.
- **Reproducible checks.** Compare the generated interpreter with a local
  php-wasm build using `make verify`. See the [benchmark results](docs/benchmarks.md)
  and [WordPress workloads](bench/WORDPRESS.md).

## Calling between Go and PHP

Using the interpreter above, call a PHP function with typed Go arguments.

```go
ctx := context.Background()
sum, err := p.Call(ctx, "array_sum", php.ValueOf([]int{19, 23}))
if err != nil {
    panic(err)
}
n, err := php.As[int](sum)
if err != nil {
    panic(err)
}
fmt.Println(n) // 42
```

In the other direction, register a Go function before evaluating PHP.

```go
err = p.Bind("answer", func(context.Context, []php.Value) (php.Value, error) {
    return php.ValueOf(42), nil
})
if err != nil {
    panic(err)
}
r, err := p.Eval(ctx, `echo answer();`)
if err != nil || r.Error != nil {
    panic(fmt.Sprintf("%v %v", err, r.Error))
}
fmt.Println(r.Stdout) // 42
```

Values cross by JSON copy. `Call` writes output to the configured streams
and returns the PHP return value. See the [library guide](docs/library.md)
for file execution, error handling, callbacks and extension examples.

## Serving PHP applications

```go
// Import github.com/syumai/go-php/phphttp and net/http.
handler := phphttp.Handler(php.Config{Root: "examples/shop"}, "public/index.php")
return http.ListenAndServe("127.0.0.1:8080", handler)
```

For [FastCGI](docs/gphp.md#fastcgi), pass the same handler to
`net/http/fcgi.Serve` or run `gphp fcgi run examples/shop/public/index.php`
behind Nginx on `127.0.0.1:9000`. The CLI supports
[static, dynamic and ondemand worker pools](docs/gphp.md#process-management)
and [early responses](docs/gphp.md#finish-the-response-early) with
`fastcgi_finish_request()`.

Each request gets a fresh interpreter. See the [HTTP guide](docs/library.md#serve-a-front-controller-with-nethttp)
and [Laravel, WordPress and other examples](https://github.com/syumai/go-php-examples).

## The gphp command

Install with Go 1.25 or later.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
```

Try `gphp run -r 'echo PHP_VERSION, PHP_EOL;'` from any directory.
For a project with a front controller and a lockfile, gphp installs
dependencies on first use if vendor/ is absent.

```sh
gphp get psr/log@3.0.2             # add a package
gphp mod tidy                      # resolve composer.json into composer.lock
gphp mod download                  # install locked packages
gphp clean -modcache               # clear the gphp package cache
gphp run script.php Ada            # run a script with arguments
gphp run -l script.php             # check syntax
gphp test -v -j 2                  # run PHP test scripts
gphp test -c -o project.test       # package tests and dependencies
gphp build -o hello script.php     # build a single executable
gphp http run public/index.php
gphp http build -o server public/index.php
gphp image build -http -t demo:local public/index.php
```

Use the [CLI guide](docs/gphp.md) for installation options, application
roots, file exclusions and Docker builds. The Go toolchain builds binaries.
No system PHP or Composer is required. The [sample project](examples/shop)
runs with `gphp run examples/shop/public/index.php Ada` from this checkout.

### PECL and PIE extensions

Use `gphp ext list` to see available versions and where the code runs.
Select individual extensions with `-ext` and repeat the flag to combine
them. The [built-in modules](docs/gphp.md#pecl-extensions) run inside the
WASI interpreter. The [native SDK](ext#pecl-and-pie-packages) builds
Base58, Stem, UUID and LZF for the host with `link` or `load`. Both native modes run
with host privileges.

```sh
gphp ext list
gphp run -ext pecl:ds -r 'echo (new Ds\Set([1, 1, 2]))->count();'
gphp run -ext pecl:igbinary,pecl:msgpack -m
gphp run -ext pie:pecl/uuid -r 'echo uuid_create(UUID_TYPE_RANDOM), PHP_EOL;'
GPHPNATIVE=load gphp build -ext pecl:lzf -ext pie:pecl/uuid -o check examples/ext/packages.php
./check
```

See [versions and limitations](docs/gphp.md#pecl-extensions) for
offline-only Redis support and known msgpack decoding failures.

### Add C extensions

Build a [C extension](ext) once and reuse it with `-ext`. The SDK follows
[gperl's XS approach](https://github.com/goccy/go-perl/tree/main/xs).
The default links trusted native code with cgo. Set `GPHPNATIVE=load`
to embed a shared library and load it at runtime. Both modes run with
host privileges.

```sh
gphp ext build -o demo.gphpext examples/ext/demo.c
gphp build -ext demo.gphpext -o hello examples/ext/index.php
./hello
```

## Supply-chain verification

Run `make verify-release` with the GitHub CLI to check the signed
[php-wasm release](https://github.com/syumai/php-wasm/releases) provenance
for the Go bridge and the phpwasm2go file manifest. The command also checks
the file hashes in the downloaded module against that manifest.

The [reactor checksum](php-wasi.sha256) identifies the Wasm input.
`make verify` checks it and compares the generated Go files and memory image
against a [php-wasm](https://github.com/syumai/php-wasm) build.
See [development and regeneration](docs/development.md) for the commands.

## License

- **Original go-php code** is licensed under [MIT](LICENSE). This covers
  the Go API, `gphp`, tests and benchmarks written for this project.
- **The PHP 8.6.1 interpreter** and its initial memory image ship in the
  [phpwasm2go module](https://github.com/syumai/phpwasm2go). PHP and Zend
  retain their [BSD 3-Clause terms](https://github.com/syumai/phpwasm2go/blob/main/LICENSE).
  Its [combined notices](https://github.com/syumai/phpwasm2go/blob/main/THIRD_PARTY_NOTICES)
  cover the linked libraries, including GNU MP under LGPLv3 or later,
  libmbfl and libbcmath.

### Using go-php in your own project

- **Depending on go-php in source form.** If you share your own source
  with only an import and Go module references, recipients fetch go-php
  separately. You can choose the license for your own code.
- **Vendoring or copying go-php.** When you run `go mod vendor` for a
  program that imports go-php, the vendor tree includes the translated
  interpreter and its memory image. Preserve the MIT notice, upstream
  license texts, copyright notices and disclaimers.
  Include the corresponding sources and changes required by the bundled
  libraries. Check the actual contents of your archive.
- **Shipping a binary or container.** A Go host, `gphp` itself and
  executables built with `gphp build` embed the runtime. Include the
  notices and license texts, including the GPLv3 and
  LGPLv3 texts for GNU MP. Provide the source and build
  materials recipients need to relink with modified libraries. Review
  the [distribution checklist](DISTRIBUTION.md) before shipping.
- **PHP applications and output.** Running a script leaves its license
  unchanged. Review any code, templates, assets or data you distribute
  with the application or reproduce in its output.

Generate a starting set of notices with
`gphp licenses -binary ./hello > THIRD-PARTY-NOTICES.txt`.
The [CLI guide](docs/gphp.md#generating-distribution-notices) explains
what the report covers. Source delivery and relinking require separate
steps. The license texts govern. This summary is not legal advice.

This product includes PHP software, freely available from https://www.php.net/.

Portions of this software are copyright © 2026 The FreeType Project
(https://freetype.org). All rights reserved. This software is based in
part on the work of the FreeType Team. See the [component texts](https://github.com/syumai/phpwasm2go/blob/main/THIRD_PARTY_NOTICES).
