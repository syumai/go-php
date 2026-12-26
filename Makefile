PHP_WASM ?= ../php-wasm
.PHONY: generate sync test vet

generate:
	$(MAKE) -C "$(PHP_WASM)" generate
	$(MAKE) sync

# Only replace the generator-owned paths. request.go is maintained here.
sync:
	test -f "$(PHP_WASM)/build/internal/internal/wasm2go/data.bin"
	test -f "$(PHP_WASM)/build/internal/php.go"
	rm -rf internal/internal/wasm2go
	mkdir -p internal/internal
	cp -R "$(PHP_WASM)/build/internal/internal/wasm2go" internal/internal/
	cp "$(PHP_WASM)/build/internal/php.go" internal/
	cd "$(PHP_WASM)" && shasum -a 256 php-wasi.wasm > "$(CURDIR)/php-wasi.sha256"

test:
	CGO_ENABLED=0 go test ./...

# wasm2go's goto-based control flow triggers unreachable in generated code.
vet:
	go vet . ./cmd/... ./internal
	go vet -unreachable=false ./internal/internal/wasm2go/...
