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
cat > app/demo.test.php <<'PHP'
<?php
require __DIR__.'/index.php';
try { demo_join('one'); throw new Exception('arity not checked'); } catch (RuntimeException $e) {}
try { demo_join(str_repeat('a',65536),''); throw new Exception('size not checked'); } catch (RuntimeException $e) {}
PHP
unset GPHPNATIVE
if GPHPNATIVE=wasm "$gphp" ext build -o invalid app/demo.c 2>error; then exit 1; fi
grep -q 'want link or load' error
if "$gphp" ext build -wasm -o invalid app/demo.c 2>error; then exit 1; fi
grep -q 'flag provided but not defined' error
mkdir legacy
echo '{"ABI":1,"Mode":"wasm"}' >legacy/gphp-extension.json
if "$gphp" build -ext legacy -o invalid app/index.php 2>error; then exit 1; fi
grep -q 'unsupported extension backend' error
test ! -e invalid
"$gphp" ext build -o default app/demo.c
test -s default/module.o
test "$("$gphp" run -ext app/demo.c app/index.php)" = 'Hello, PHP!'
for mode in link load; do
    echo "Checking $mode"
    mkdir "$mode-src"
    cp app/demo.c "$mode-src/"
    case "$mode" in
        link) echo '<package><channel>pecl.php.net</channel><name>Demo</name><version><release>1.0</release></version></package>' > "$mode-src/package.xml" ;;
        load) echo '{"name":"example/demo","type":"php-ext","php-ext":{"extension-name":"demo"}}' > "$mode-src/composer.json" ;;
    esac
    GPHPNATIVE=$mode "$gphp" ext build -o "$mode" "$mode-src"
    "$gphp" build -ext "$mode" -o "cli-$mode" app/index.php
    test "$(./cli-"$mode")" = 'Hello, PHP!'
    "$gphp" run -ext "$mode" -ext pecl:ds -r '
        $values = new Ds\Set([Demo::scale(2.25, true), 4.5]);
        if ($values->count() !== 1 || extension_loaded("redis")) exit(1);'
done
test "$("$gphp" run -ext link -r 'echo demo_answer();')" = 42
test "$(echo '<?php echo demo_answer();' | "$gphp" run -ext load -)" = 42
test "$("$gphp" run -ext load app/index.php)" = 'Hello, PHP!'
"$gphp" test -c -ext default -o tests -root app demo.test.php
"$gphp" http build -readonly -ext load -o server app/index.php
if [ -n "${ZLIB_PREFIX:-}" ]; then
    "$gphp" ext build -I "$ZLIB_PREFIX/include" -o compress app/compress.c "$ZLIB_PREFIX/lib/libz.a"
    "$gphp" build -ext default -ext compress -o compression app/compression.php
    ./compression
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
