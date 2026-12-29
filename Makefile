PHP_WASM ?= ../php-wasm
export PHP_WASM
PHP_WASM_VERSION ?= v0.2.0
export CGO_ENABLED := 0

# Avoid slow optimization of two large generated packages in Go 1.25.
ifneq ($(filter go1.25.%,$(shell go env GOVERSION)),)
FLAGS := -gcflags='github.com/syumai/phpwasm2go/p5=-N -l' -gcflags='github.com/syumai/phpwasm2go/p10=-N -l'
endif

.PHONY: build gphp test vet generate sync verify verify-release packagist tool-tests compatibility
build: gphp
gphp:
	go build $(FLAGS) -buildvcs=false -ldflags="-s -w" -o bin/gphp ./cmd/gphp
test:
	go test $(FLAGS) ./...
vet:
	go vet . ./cmd/... ./internal ./internal/app ./internal/download ./internal/fpm ./internal/gphp ./internal/mod ./internal/oci ./phphttp ./phpintl
	go vet -unreachable=false github.com/syumai/phpwasm2go/...
generate:
	$(MAKE) -C "$(PHP_WASM)" generate
	$(MAKE) sync
sync verify:
	sh scripts/wasm.sh $@
verify-release:
	sh scripts/verify-release.sh "$(PHP_WASM_VERSION)"
packagist tool-tests compatibility:
	python3 -m unittest discover -s compatibility
	./compatibility/run.sh $@

.PHONY: test-fcgi test-gphp test-argon2 test-extensions bench bench-build bench-compare bench-wordpress
test-fcgi: gphp
	python3 scripts/test-fcgi.py
	python3 scripts/test-fpm.py
test-gphp test-argon2: gphp
	sh scripts/$@.sh
test-extensions: gphp
	python3 scripts/test-extensions.py "$(PHP_WASM)/.wasmify/source/php-src"
bench:
	go test $(FLAGS) -run '^TestRunFootprint$$' -v .
	go test $(FLAGS) -run '^$$' -bench BenchmarkRun -benchmem -benchtime=250ms -count=10 .
bench-build:
	python3 scripts/bench-build.py
bench-compare:
	sh bench/run.sh
bench-wordpress: gphp
	sh bench/run.sh wordpress
