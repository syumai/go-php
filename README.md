# go-php

[![Go Reference](https://pkg.go.dev/badge/github.com/syumai/go-php.svg)](https://pkg.go.dev/github.com/syumai/go-php)

**Embed PHP 8.6 in a Go program and ship a single binary.**

[php-wasm](https://github.com/syumai/php-wasm/tree/0c2f562) builds the PHP 8.6.1
C sources for WASI with Wasmify. [wasm2go](https://github.com/goccy/wasm2go/tree/v0.9.1)
translates the interpreter into Go packages. This module includes the generated
code and initial memory image. It has no external Go dependencies and runs
without cgo, a PHP installation or a WebAssembly runtime.

## Highlights

- Render mixed HTML and PHP documents or execute PHP scripts from Go.
- Run concurrent requests with independent interpreter state.
- Cancel a running script with a Go context.
- Capture binary output and diagnostics separately.

## Installation

Requires Go 1.25 or later. Go 1.27.5 is recommended for faster builds.

```sh
go get github.com/syumai/go-php
go install github.com/syumai/go-php/cmd/go-php@latest
```

## Synopsis

### Render a PHP document with a deadline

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
    ctx := context.Background()
    rt, err := php.New(ctx)
    if err != nil {
        log.Fatal(err)
    }
    defer rt.Close(ctx)

    runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    result, err := rt.Run(runCtx, "Total <?= array_sum([10, 20, 12]) ?>")
    if err != nil {
        log.Print(err)
        return
    }
    if result.Status != 0 {
        log.Print(result.Stderr)
        return
    }
    fmt.Println(result.Stdout) // Total 42
}
```

### Call Go from PHP

Use `Runtime.Bind` to register a named Go function for subsequent `Run` calls.
This example uses `context`, `errors` and `strings` from the standard library.

```go
err := rt.Bind("go_upper", func(ctx context.Context, args []php.Value) (php.Value, error) {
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
    log.Fatal(err)
}
result, err := rt.Run(ctx, `<?= go_upper("hello") ?>`)
// result.Stdout == "HELLO"
```

Each request snapshots the bindings. Rebinding a name replaces its function
for future runs. Use unique ASCII names that avoid PHP builtins and reserved
words. Arguments are positional and JSON-compatible values cross by copy.
Use `As[T]` to decode an argument into a struct, slice or scalar. Go maps and
structs return as PHP objects. Callback errors become catchable PHP
`RuntimeException` messages, so keep sensitive details out of them.
Callbacks must support concurrent calls and honor context cancellation.

### Exchange binary strings

Use `RunWithHost` for a single low-level callback without named bindings. PHP can exchange binary strings
with it through `go_call`. Use JSON for structured arguments and validate them
in Go before accessing other services.

```go
result, err := rt.RunWithHost(ctx, `<?= go_call("hello") ?>`,
    func(ctx context.Context, input string) (string, error) {
        return strings.ToUpper(input), nil
    })
// result.Stdout == "HELLO"
```

A callback error fails the request. The callback must honor context cancellation.
Only use trusted PHP with this API. The function is prepended to the document,
so use scripts without a leading namespace or strict_types declaration.
Two private in-memory WASI files carry the request and reply. The callback
can be invoked by direct file operations too. No host filesystem is mounted.
A runtime without bindings exposes no callback through `Run`.

### Use the command line

From a checkout of this repository:

```sh
make build  # Build the release CLI at bin/go-php
echo '<?php echo PHP_VERSION, " ", 6 * 7;' | CGO_ENABLED=0 go run ./cmd/go-php
# 8.6.1 42
go run ./cmd/go-php -timeout 2s example.php
```

## Status and limits

- Each Run call gets a fresh PHP instance. Its linear memory is released on return.
  A Runtime supports concurrent requests. Close signals active requests to stop.
- Include PHP opening tags. Source is limited to 16 MiB and cannot contain NUL.
  Output can contain binary data. Combined stdout and diagnostics over 8 MiB
  produce ErrOutputLimit. Linear memory is capped at 256 MiB per instance.
- Check Result.Status and Stderr for syntax errors and exceptions. The embedding
  status does not preserve the value of exit(n). Timeouts and runtime failures
  return Go errors. The CLI defaults to a five-second deadline.
- The default WASI configuration exposes no host files or environment variables.
  Fibers, OPcache, dynamic extensions, networking and subprocesses are unavailable.
  This experimental build has not been audited for running untrusted code.

## Benchmarks

All three hosts run the **same PHP 8.6.1 documents**. The tables show median
wall time over ten samples on an Apple M2 Pro (macOS 27.3.1 arm64, Go 1.27.5,
Node.js 26.15.1). Each run checks its output. See the [benchmark suite](bench)
and [raw benchstat samples](bench/results).

### Embedded requests

Each worker loads the source and runs one warm-up request before timing.
Each timed request gets a fresh interpreter. Native PHP uses the Embed SAPI,
go-php reuses the initial image, and Node.js reuses the compiled WASI module.

| Workload | Native PHP | go-php | php-wasm (Node.js) |
| --- | ---: | ---: | ---: |
| `<?= 42 ?>` | 1.448 ms | 1.269 ms | 4.153 ms |
| Loop, 200,000 iterations | 2.172 ms | 4.090 ms | 6.678 ms |
| Recursive Fibonacci(28) | 13.530 ms | 40.712 ms | 43.351 ms |
| Parsedown 1.8.0, 100 sections | 4.133 ms | 5.951 ms | 10.747 ms |
| Composer Semver 3.4.4, 200 versions | 3.973 ms | 6.382 ms | 11.091 ms |
| WordPress 6.9.1, boot and render one post | 107.958 ms | 203.798 ms | 176.248 ms |

### Command-line execution

Each sample launches a process, pipes the source to stdin and waits for exit.
The native command is `php -n`. The WASI column includes Node.js startup and
WebAssembly compilation.

| Workload | Native PHP | go-php | php-wasm (Node.js) |
| --- | ---: | ---: | ---: |
| `<?= 42 ?>` | 5.641 ms | 15.483 ms | 78.087 ms |
| Loop, 200,000 iterations | 6.470 ms | 18.331 ms | 84.221 ms |
| Recursive Fibonacci(28) | 17.777 ms | 55.345 ms | 144.025 ms |
| Parsedown 1.8.0, 100 sections | 8.769 ms | 20.743 ms | 147.857 ms |
| Composer Semver 3.4.4, 200 versions | 9.170 ms | 22.055 ms | 152.041 ms |
| WordPress 6.9.1, boot and render one post | 179.699 ms | 285.527 ms | 412.102 ms |

The WordPress case loads wp-settings.php, creates a WP_Post and applies
the_content filters to 20 paragraphs. It excludes SQL and HTTP. The common
fixture packs the PHP files into a 13.06 MB document to run on all three
hosts. In a separate [native CLI control](bench/native/files.py), loading the
files directly from disk took **101.743 ms** for the same rendered output.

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

The [build results](benchmarks/build.txt) are medians of three trials per
checkout, alternating order. Each cold build uses a new GOCACHE and
`go build -buildvcs=false`, including the standard library. PHP compilation
and code generation are excluded. Both Python scripts accept two checkout
paths for side-by-side runs. Build the stripped CLI in each before timing startup.

## Build options

Use Go 1.27.5 and `go build ./cmd/go-php` for development. `make build` disables
cgo and strips debugging information and symbol tables. Go 1.25 can spend minutes
optimizing packages p3 and p7. On that compiler series, `make build` and `make test`
pass `-N -l` to these two packages alone.

[wasm2go](https://github.com/goccy/wasm2go/blob/v0.9.1/docs/large-modules.md)
precompiles eight packages with large functions into assembly on amd64 and arm64.
Smaller functions and other CPUs use Go implementations. The 39 generated chunks
compile in six parallel chains. Use `go build -p 2 ./cmd/go-php` to limit memory use.

## Verifying provenance and regenerating the interpreter

Following [go-python](https://github.com/goccy/go-python), internal/request.go
creates one Wasmify module per request. It invokes generated service method 0
and connects context cancellation to wasm2go.Interrupt. The generator owns
internal/php.go and internal/internal/wasm2go/. The compressed initial memory
image in data.bin.gz is decompressed once and copied for each request.

```sh
make test          # Test all packages with cgo disabled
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

## License

This product includes PHP software, freely available from https://www.php.net/.
See LICENSE.php, LICENSE.wasmify and LICENSE.wasm2go.
