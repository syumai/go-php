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
test -s sdk/include/gphp_memory.h
cat > app/demo.test.php <<'PHP'
<?php
require __DIR__.'/index.php';
try { demo_join('one'); throw new Exception('arity not checked'); } catch (RuntimeException $e) {}
if (demo_join(str_repeat('a',65536),'') !== false) throw new Exception('size not checked');
if (function_exists('__gphp_native') || function_exists('__gphp_extension')) throw new Exception('unexpected dispatcher');
$bad = 'unchanged';
try { demo_total([1], $bad); throw new Exception('type not checked'); } catch (ValueError $e) {}
$big = str_repeat("x\0", 8 << 20);
if (demo_length($big) !== (16 << 20)) throw new Exception('memory growth');
$again = 1;
if (demo_total([2], $again) !== 1 || $again !== 3) throw new Exception('stale memory');
if ($bad !== 'unchanged') throw new Exception('unexpected mutation');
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
echo '{"ABI":2,"Mode":"link"}' >legacy/gphp-extension.json
if "$gphp" build -ext legacy -o invalid app/index.php 2>error; then exit 1; fi
grep -q 'rebuild legacy' error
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
cat >app/server.php <<'PHP'
<?php
if (isset($_FILES['doc'])) {
    echo file_get_contents($_FILES['doc']['tmp_name']);
    return;
}
require __DIR__.'/index.php';
PHP
"$gphp" http build -readonly -ext load -o server app/server.php
if [ -n "${ZLIB_PREFIX:-}" ]; then
    "$gphp" ext build -I "$ZLIB_PREFIX/include" -o compress app/compress.c "$ZLIB_PREFIX/lib/libz.a"
    "$gphp" build -ext default -ext compress -o compression app/compression.php
    ./compression
fi
# Cancel a running guest after native calls, then reuse the same host process.
mkdir app/lifetime
cat >app/lifetime/ATest.php <<'PHP'
<?php
if (demo_answer() !== 42) exit(2);
while (true) { demo_length("still running"); }
PHP
cat >app/lifetime/BTest.php <<'PHP'
<?php
$value = 0;
if (demo_total([42], $value) !== 1 || $value !== 42) exit(3);
PHP
for mode in link load; do
    if "$gphp" test -j 1 -timeout 2s -ext "$mode" -root app lifetime >checks 2>errors; then exit 1; fi
    grep -q 'deadline exceeded' errors
    grep -q '^ok lifetime/BTest.php' checks
done
rm -r app default link load
./cli-link
./cli-load
./tests -isolate -timeout 15s
addr=127.0.0.1:${PORT:-18412}
./server -addr "$addr" >server.log 2>&1 &
server=$!
sleep 1
kill -0 "$server"
for i in 1 2 3 4; do
    test "$(curl -fsS --max-time 20 "http://$addr/")" = 'Hello, PHP!' || { cat server.log >&2; exit 1; }
done
printf upload >payload
test "$(curl -fsS --max-time 20 -F doc=@payload "http://$addr/")" = upload
echo 'Extension checks passed'
