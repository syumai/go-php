#!/bin/sh
# Exercise the same guest in all standalone build modes, without system PHP.
set -eu
gphp=${GPHP:-"$PWD/bin/gphp"}
work=$(mktemp -d)
server=
cleanup() {
    if [ -n "$server" ]; then
        kill "$server" 2>/dev/null || true
        wait "$server" 2>/dev/null || true
    fi
    rm -r "$work"
}
trap cleanup EXIT
cp -R testdata/purego "$work/app"
cd "$work/app"
"$gphp" build -purego -o ../cli check.php
"$gphp" http build -purego -readonly -o ../server check.php
"$gphp" test -c -purego -o ../tests
cd ..
rm -r app
test "$(./cli)" = 'purego ok'
./tests
"$gphp" licenses -binary ./cli > notices
grep -Fq 'Pure Go extensions' notices
grep -Fq '===== LICENSE.php =====' notices
if grep -Eq '===== LICENSE\.(icu|gmp|libzip|openssl) =====' notices; then
    echo 'Unexpected optional dependency' >&2
    exit 1
fi
addr=127.0.0.1:${PORT:-18381}
./server -addr "$addr" > server.log 2>&1 &
server=$!
sleep 1
kill -0 "$server"
for i in 1 2; do
    test "$(curl -fsS --max-time 20 "http://$addr/")" = 'purego ok' || { cat server.log >&2; exit 1; }
done
echo 'Pure Go CLI, test binary and HTTP server passed'
