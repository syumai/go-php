# go-php

[![Packagist compatibility](https://github.com/syumai/go-php/actions/workflows/compatibility.yml/badge.svg?branch=main)](https://github.com/syumai/go-php/actions/workflows/compatibility.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/syumai/go-php.svg)](https://pkg.go.dev/github.com/syumai/go-php)

**Embed PHP 8.6 in Go or build a PHP application into a standalone executable.**

[php-wasm](https://github.com/syumai/php-wasm/tree/91ccf13) compiles PHP 8.6.1
from C to WebAssembly with Wasmify. [wasm2go](https://github.com/goccy/wasm2go)
translates it to Go. The interpreter and its initial memory image ship with
the module. Running your program requires neither PHP nor a Wasm runtime.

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
- **Built-in extensions.** PDO SQLite, OpenSSL, intl, GMP, GD with FreeType,
  Argon2, DOM, XML, mbstring and BCMath are included. The interpreter cannot
  load native PHP extensions at runtime.
- **Go and PHP calls.** Invoke named functions and static methods with
  `Call` and expose Go callbacks to PHP with `Bind`.
- **HTTP applications.** [phphttp](phphttp) serves front controllers with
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

## Supply-chain verification

The [reactor checksum](php-wasi.sha256) identifies the Wasm input.
`make verify` checks it and compares the generated Go files and memory image
against a [php-wasm](https://github.com/syumai/php-wasm) build.
See [development and regeneration](docs/development.md) for the commands.

## License

Original project code is licensed under [MIT](LICENSE). Third-party
components retain their own terms, including in generated code.

### Using go-php in your own project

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
