PHP_WASM ?= ../php-wasm

# Go 1.25 spends minutes optimizing the large functions in chunks p5 and p10.
# Limit the workaround to these chunks and compiler series.
ifneq ($(filter go1.25.%,$(shell go env GOVERSION)),)
GO_BUILD_FLAGS := -gcflags='github.com/syumai/go-php/internal/internal/wasm2go/p5=-N -l' -gcflags='github.com/syumai/go-php/internal/internal/wasm2go/p10=-N -l'
endif

.PHONY: generate sync test vet

generate:
	$(MAKE) -C "$(PHP_WASM)" generate
	$(MAKE) sync

# Only replace the generator-owned paths. request.go is maintained here.
sync:
	test -f "$(PHP_WASM)/build/internal/internal/wasm2go/data.bin.gz"
	test -f "$(PHP_WASM)/build/internal/php.go"
	rm -rf internal/internal/wasm2go
	mkdir -p internal/internal
	cp -R "$(PHP_WASM)/build/internal/internal/wasm2go" internal/internal/
	cp "$(PHP_WASM)/build/internal/php.go" internal/
	cd "$(PHP_WASM)" && shasum -a 256 php-wasi.wasm > "$(CURDIR)/php-wasi.sha256"

test:
	CGO_ENABLED=0 go test $(GO_BUILD_FLAGS) ./...

# wasm2go's goto-based control flow triggers unreachable in generated code.
vet:
	go vet . ./cmd/... ./internal ./internal/app ./phphttp ./phpintl
	go vet -unreachable=false ./internal/internal/wasm2go/...

.PHONY: gphp
gphp:
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -buildvcs=false -ldflags="-s -w" -o bin/gphp ./cmd/gphp

.PHONY: build bench-build
build: gphp

bench-build:
	python3 scripts/bench-build.py

.PHONY: bench
bench:
	CGO_ENABLED=0 go test $(GO_BUILD_FLAGS) -run "^TestRunFootprint$$" -v .
	CGO_ENABLED=0 go test $(GO_BUILD_FLAGS) -run "^$$" -bench BenchmarkRun -benchmem -benchtime=250ms -count=10 .

.PHONY: bench-compare
bench-compare:
	sh bench/run.sh

.PHONY: test-gphp
test-gphp: gphp
	sh scripts/test-gphp.sh

.PHONY: bench-wordpress
bench-wordpress: gphp
	cd bench && sh run.sh wordpress

.PHONY: test-argon2
test-argon2: gphp
	sh scripts/test-argon2.sh

.PHONY: test-extensions
test-extensions: gphp
	python3 scripts/test-extensions.py "$(PHP_WASM)/.wasmify/source/php-src"

.PHONY: packagist compatibility
packagist compatibility:
	python3 -m unittest discover -s compatibility
	./compatibility/run.sh $(if $(filter compatibility,$@),full,packages)
