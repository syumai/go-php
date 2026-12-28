# Build options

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
make verify        # Compare generated files and check the reactor digest
make sync          # Import generated code and record the reactor digest
(cd ../php-wasm && shasum -a 256 -c ../go-php/php-wasi.sha256)
```

Generated goto-based control flow triggers unreachable diagnostics in go vet.
The vet target disables that check only for the generated wasm2go packages.
