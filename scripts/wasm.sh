#!/bin/sh
# The Go module owns only the bridge. php-wasm maintains the runtime separately.
set -eu
src=${PHP_WASM:-../php-wasm}
bridge="$src/build/internal/php.go"
test -f "$bridge"
test -f "$src/php-wasi.wasm"
case "$1" in
    sync)
        cp "$bridge" internal/php.go
        (cd "$src" && shasum -a 256 php-wasi.wasm) > php-wasi.sha256
        ;;
    verify)
        digest="$PWD/php-wasi.sha256"
        (cd "$src" && shasum -a 256 -c "$digest")
        cmp "$bridge" internal/php.go
        runtime=$(go list -m -f '{{.Dir}}' github.com/syumai/phpwasm2go)
        test -n "$runtime"
        cmp "$runtime/php-wasi.sha256" php-wasi.sha256
        make -C "$src" verify-runtime PHPWASM2GO="$runtime"
        ;;
    *) exit 2 ;;
esac
