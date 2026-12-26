#!/bin/sh
set -eu
cd "$(dirname "$0")"
bench="$PWD"
wasm=$(cd ../../php-wasm && pwd)
src="${PHP_BUILD:-$bench/.work/php-8.5.0}"
python3 prepare.py
if [ ! -x "$src/sapi/cli/php" ] || [ ! -f "$src/libs/libphp.a" ]; then
    mkdir -p "$src"
    tar -xf .work/php-8.5.0.tar.xz -C "$src" --strip-components=1
    (cd "$src" && ./configure --disable-all --enable-cli --disable-cgi --disable-phpdbg \
        --enable-embed=static --without-pear --enable-ctype --enable-tokenizer \
        --without-pcre-jit --disable-opcache-jit && make -j"${JOBS:-4}")
fi
make -C "$src" -f "$bench/native/worker.mk" worker BENCH="$bench" WASM="$wasm"
php="$src/sapi/cli/php"
test "$("$php" -n -r 'echo PHP_VERSION;')" = "8.5.0"
python3 prepare.py "$php"
make -C .. build
CGO_ENABLED=0 go build -buildvcs=false -ldflags="-s -w" -o .work/go .
python3 compare.py "$php"
python3 native/files.py "$php"
