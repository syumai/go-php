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
the bridge in `internal/php.go` and the separate `github.com/syumai/phpwasm2go` module. The compressed initial memory
image in data.bin.gz is decompressed once and copied for each request.

```sh
make test          # Test all packages with cgo disabled
make test-gphp     # Run standalone binaries after removing the sample source copy
make vet           # Check handwritten and generated code separately
go test -race .    # Check concurrency and cancellation
make bench-build   # Three cold builds, requires Python 3
make generate      # Regenerate in php-wasm and sync the bridge
make -C ../php-wasm go  # Rebuild from PHP sources
make verify-release # Check the signed release and module without sibling checkouts
make verify        # Compare generated files and check the reactor digest
make sync          # Import the service bridge and record the reactor digest
(cd ../php-wasm && shasum -a 256 -c ../go-php/php-wasi.sha256)
```

Generated goto-based control flow triggers unreachable diagnostics in go vet.
The vet target disables that check only for the generated wasm2go packages.

## Updating the pinned interpreter

End users need only Go. Maintainers can use sibling checkouts of php-wasm
and phpwasm2go to test a new translation. Run from the go-php root.

```sh
make -C ../php-wasm go sync-runtime verify-runtime
make sync
go mod edit -replace=github.com/syumai/phpwasm2go=../phpwasm2go
GPHP_RUNTIME_DIR="$(cd ../phpwasm2go && pwd)" make test test-gphp verify
go mod edit -dropreplace=github.com/syumai/phpwasm2go
```

The default runtime uses [php-wasm v0.3.1](https://github.com/syumai/php-wasm/releases/tag/v0.3.1).
It translates the php-8.6.1-3 reactor with support for host-supplied uploads.
Use the v0.3.1 recipe to reproduce the Go translation from this reactor.
Use `make verify` for a local source build. It checks consistency without
authenticating a release.

For a release, publish a version tag in php-wasm first. Import the
attested translation in phpwasm2go with `make bundle PHP_WASM_VERSION=<tag>`
and publish that module. Use the matching `php_wasm2go.go` release asset
as `internal/php.go` and update `PHP_WASM_VERSION` in the Makefile.
Pin the runtime with
`go get github.com/syumai/phpwasm2go@<revision>` and run `go mod tidy`,
`make verify-release`, `make verify` and `make compatibility` before publishing go-php.
Keep local replacements out of the published module. The Go command
ignores replacements in dependencies. Set `GPHP_RUNTIME_DIR` for local
`gphp build` and `gphp test -c` runs that need a modified runtime.
