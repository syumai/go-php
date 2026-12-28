#!/bin/sh
# Maintain only the two generator-owned paths.
set -eu
src=${PHP_WASM:-../php-wasm}
target=internal/internal/wasm2go
test -f "$src/build/$target/data.bin.gz"
test -f "$src/build/internal/php.go"
test -f "$src/php-wasi.wasm"
case "$1" in
    sync)
        rm -rf "$target"
        cp -R "$src/build/$target" "$target"
        cp "$src/build/internal/php.go" internal/php.go
        (cd "$src" && shasum -a 256 php-wasi.wasm) > php-wasi.sha256
        ;;
    verify)
        digest="$PWD/php-wasi.sha256"
        (cd "$src" && shasum -a 256 -c "$digest")
        cmp "$src/build/internal/php.go" internal/php.go
        diff -qr "$src/build/$target" "$target"
        ;;
    *) exit 2 ;;
esac
