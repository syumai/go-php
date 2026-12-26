# go-php

Run PHP 8.5.0 from Go or the command line. [php-wasm](https://github.com/syumai/php-wasm/tree/4203ed9d00d31a0e6204365ac4d76c3d8fa16cb4)
builds the PHP C sources for WASI, then [wasm2go](https://github.com/goccy/wasm2go/tree/v0.9.1)
translates the interpreter into Go packages. The generated code and initial memory
image are included. Go 1.25+ is sufficient. No external Go modules, PHP, Node.js,
Wasm runtime or cgo are required.

```sh
make build  # Build the release CLI at bin/go-php
echo '<?php echo PHP_VERSION, " ", 6 * 7;' | CGO_ENABLED=0 go run ./cmd/go-php
# 8.5.0 42
go run ./cmd/go-php -timeout 2s example.php
```

## Go API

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
    if err != nil { log.Fatal(err) }
    defer rt.Close(ctx)

    runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    result, err := rt.Run(runCtx, "Total <?= array_sum([10, 20, 12]) ?>")
    if err != nil { log.Print(err); return }
    if result.Status != 0 { log.Print(result.Stderr); return }
    fmt.Println(result.Stdout)
}
```

- Each Run call gets a fresh PHP instance. Its linear memory is released on return.
  A Runtime supports concurrent requests. Close signals active requests to stop.
- Include PHP opening tags. Source is limited to 16 MiB and cannot contain NUL.
  Output can contain binary data. Combined stdout and diagnostics over 8 MiB
  produce ErrOutputLimit. Linear memory is capped at 256 MiB per instance.
- Check Result.Status and Stderr for syntax errors and exceptions. The embedding
  status does not preserve the value of exit(n). Timeouts and runtime failures
  return Go errors. The CLI defaults to a five-second deadline.
- The empty WASI configuration exposes no host files or environment variables.
  Fibers, OPcache, dynamic extensions, networking and subprocesses are unavailable.
  This experimental build has not been audited for running untrusted code.

## Build options

Use Go 1.27.5 and `go build ./cmd/go-php` for development. `make build` disables
cgo and strips debugging information and symbol tables. Go 1.25 can spend minutes
optimizing package p4. On that compiler series, `make build` and `make test`
pass `-N -l` to that package alone.

[wasm2go](https://github.com/goccy/wasm2go/blob/v0.9.1/docs/large-modules.md)
precompiles eight packages with large functions into assembly on amd64 and arm64.
Smaller functions and other CPUs use Go implementations. The 38 generated chunks
compile in six parallel chains. Use `go build -p 2 ./cmd/go-php` to limit memory use.

## CLI benchmarks

Apple M2 Pro (12 cores, 16 GiB), macOS arm64, Go 1.27.5, CGO_ENABLED=0.
We alternated three runs each of [8ef0e87](https://github.com/syumai/go-php/tree/8ef0e8708cebca6f9663c80a50e36cd02ff19fe5)
and the code generated from php-wasm 4203ed9.

| Metric | Before | After |
| --- | ---: | ---: |
| Cold build, median | 18.882 s | 5.930 s |
| Unchanged rebuild, median | 0.101 s | 0.071 s |
| Default binary | 28,395,762 B | 24,839,874 B |
| Both built with -ldflags="-s -w" | 18,808,578 B | 16,401,634 B |

Each trial runs `go build -buildvcs=false -o … ./cmd/go-php` with a fresh GOCACHE.
This includes the standard library and excludes PHP compilation and code generation.
Use `python3 scripts/bench-build.py ../go-php-before .` to compare two checkouts.

Median CLI startup through exit for `<?= 42 ?>` on stdin increased from 5.48 ms
to 15.32 ms across 30 runs per stripped binary. The Go API pays the initial
decompression cost only once per process.

## Generation and verification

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

This product includes PHP software, freely available from https://www.php.net/.
See LICENSE.php, LICENSE.wasmify and LICENSE.wasm2go.
