#!/bin/sh
set -eu
cd "$(dirname "$0")"
bench="$PWD"
src="${PHP_BUILD:-$bench/.work/php-8.6.1}"
python3 prepare.py
if [ ! -x "$src/sapi/cli/php" ] || [ ! -f "$src/libs/libphp.a" ]; then
    mkdir -p "$src"
    tar -xf .work/php-8.6.1.tar.xz -C "$src" --strip-components=1
    (cd "$src" && ./configure --disable-all --enable-cli --disable-cgi --disable-phpdbg \
        --enable-embed=static --without-pear --enable-ctype --enable-tokenizer \
        --without-pcre-jit --disable-opcache-jit && make -j"${JOBS:-4}")
fi
php="$src/sapi/cli/php"
test "$("$php" -n -r 'echo PHP_VERSION;')" = "8.6.1"
if [ "${1:-}" = wordpress ]; then
    python3 prepare.py --wordpress
    python3 native/files.py "$php"
    python3 wordpress.py "$php"
    CGO_ENABLED=0 go test -run '^$' -bench '^BenchmarkWordPress$' -benchmem -cpu=2 -benchtime=6x -count=5 . > .work/mounts.txt
    cat .work/mounts.txt
    exit
fi
python3 prepare.py "$php"
wasm=$(cd ../../php-wasm && pwd)
make -C "$src" -f "$bench/native/worker.mk" worker BENCH="$bench" WASM="$wasm"
make -C .. build
CGO_ENABLED=0 go build -buildvcs=false -ldflags="-s -w" -o .work/go .
# Avoid publishing mixed-version comparisons when the checkouts differ.
for host in ../bin/gphp .work/go .work/native node; do
    case "$host" in
        ../bin/gphp) set -- "$host" run - ;;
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
