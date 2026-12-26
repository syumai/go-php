#!/bin/sh
set -eu
cd "$(dirname "$0")"
bench="$PWD"
wasm=$(cd ../../php-wasm && pwd)
src="${PHP_BUILD:-$bench/.work/php-8.6.1}"
python3 prepare.py
if [ ! -x "$src/sapi/cli/php" ] || [ ! -f "$src/libs/libphp.a" ]; then
    mkdir -p "$src"
    tar -xf .work/php-8.6.1.tar.xz -C "$src" --strip-components=1
    (cd "$src" && ./configure --disable-all --enable-cli --disable-cgi --disable-phpdbg \
        --enable-embed=static --without-pear --enable-ctype --enable-tokenizer \
        --without-pcre-jit --disable-opcache-jit && make -j"${JOBS:-4}")
fi
make -C "$src" -f "$bench/native/worker.mk" worker BENCH="$bench" WASM="$wasm"
php="$src/sapi/cli/php"
test "$("$php" -n -r 'echo PHP_VERSION;')" = "8.6.1"
python3 prepare.py "$php"
make -C .. build
CGO_ENABLED=0 go build -buildvcs=false -ldflags="-s -w" -o .work/go .
# Avoid publishing mixed-version comparisons when the checkouts differ.
for host in ../bin/go-php .work/go .work/native node; do
    case "$host" in
        ../bin/go-php) set -- "$host" ;;
        node) set -- node --no-warnings worker.mjs "$wasm/php-wasi.wasm" ;;
        *) set -- "$host" 0 ;;
    esac
    actual=$(printf '%s' '<?= PHP_VERSION ?>' | "$@" 2>/dev/null)
    if [ "$actual" != 8.6.1 ]; then
        echo "Expected PHP 8.6.1 in $host, got $actual" >&2
        exit 1
    fi
done
python3 compare.py "$php"
python3 native/files.py "$php"
