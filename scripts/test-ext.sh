#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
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
cp -R examples/ext "$work/app"
cd "$work"
"$gphp" ext sdk sdk
test -s sdk/include/php.h
cat > counter.c <<'C'
#include <php.h>
PHP_FUNCTION(demo_count) {
    static int count;
    ZEND_PARSE_PARAMETERS_NONE();
    RETURN_LONG(++count);
}
static const zend_function_entry fns[]={ PHP_FE(demo_count,NULL) PHP_FE_END };
zend_module_entry count_module_entry={STANDARD_MODULE_HEADER,"count",fns,NULL,NULL,NULL,NULL,NULL,"1",STANDARD_MODULE_PROPERTIES};
ZEND_GET_MODULE(count)
C
cat > app/server.php <<'PHP'
<?php
if (demo_count() !== 1 || demo_count() !== 2) throw new Exception('state leaked');
require __DIR__.'/index.php';
PHP
cat > app/demo.test.php <<'PHP'
<?php
require __DIR__.'/index.php';
try { demo_join('one'); throw new Exception('arity not checked'); } catch (RuntimeException $e) {}
try { demo_join(str_repeat('a',65536),''); throw new Exception('size not checked'); } catch (RuntimeException $e) {}
PHP
unset GPHPNATIVE
if GPHPNATIVE=wasm "$gphp" ext build -o invalid app/demo.c 2>error; then exit 1; fi
grep -q 'ext build -wasm' error
"$gphp" ext build -o default app/demo.c
test -s default/module.o
test "$("$gphp" run -ext app/demo.c app/index.php)" = 'Hello, PHP!'
for mode in link load; do
    echo "Checking $mode"
    GPHPNATIVE=$mode "$gphp" ext build -o "$mode" app/demo.c
    "$gphp" build -ext "$mode" -o "cli-$mode" app/index.php
    test "$(./cli-"$mode")" = 'Hello, PHP!'
done
test "$("$gphp" run -ext load app/index.php)" = 'Hello, PHP!'
"$gphp" test -c -ext default -o tests -root app demo.test.php
"$gphp" http build -readonly -ext load -o server app/index.php
if [ -n "${WASI_SDK_PATH:-}" ]; then
    "$gphp" ext build -wasm -o wasm app/demo.c
    "$gphp" ext build -wasm -o counter counter.c
    "$gphp" http build -readonly -ext wasm -ext counter -o server app/server.php
    if [ -n "${ZLIB_WASI:-}" ]; then
        "$gphp" ext build -wasm -I "$ZLIB_WASI/include" -o compress app/compress.c "$ZLIB_WASI/lib/libz.a"
        "$gphp" build -ext wasm -ext compress -o compression app/compression.php
        ./compression
    fi
    rm -r wasm counter
fi
rm -r app default link load
./cli-link
./cli-load
./tests
addr=127.0.0.1:${PORT:-18412}
./server -addr "$addr" >server.log 2>&1 &
server=$!
sleep 1
kill -0 "$server"
for i in 1 2; do
    test "$(curl -fsS --max-time 20 "http://$addr/")" = 'Hello, PHP!' || { cat server.log >&2; exit 1; }
done
echo 'Extension checks passed'
