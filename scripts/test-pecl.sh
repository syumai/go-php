#!/bin/sh
# Check real module registration, CLI flags, notices and independent HTTP requests.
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
modules=pecl:igbinary,pecl:msgpack,pecl:ds,pecl:redis,pecl:brotli,pecl:timezonedb
mkdir "$work/app"
cd "$work/app"
cat > index.php <<'PHP'
<?php
foreach (['igbinary','msgpack','ds','redis','brotli','timezonedb','pdo_sqlite','intl'] as $name) {
    if (!extension_loaded($name)) throw new Exception($name);
}
if (!(new ReflectionFunction('igbinary_serialize'))->isInternal()) throw new Exception('not internal');
$map = new Ds\Map(['greeting' => "Hello\0東京"]);
$message = brotli_compress(msgpack_pack(igbinary_serialize($map->toArray())));
if (igbinary_unserialize(msgpack_unpack(brotli_uncompress($message))) !== $map->toArray()) throw new Exception('data');
$r = new Redis;
if ($r->isConnected() || timezone_version_get() !== '2026.6') throw new Exception('metadata');
echo 'ok';
PHP
if "$gphp" run -pecl -m 2>../removed; then exit 1; fi
grep -q 'flag provided but not defined' ../removed
"$gphp" ext build -o ../ds pecl:ds
GPHP_BUILTINS=redis "$gphp" run -ext ../ds -r 'if (!extension_loaded("ds") || extension_loaded("redis") || extension_loaded("igbinary")) exit(1);'
"$gphp" run -ext pecl:igbinary -ext pecl:msgpack -r '
foreach (["igbinary", "msgpack"] as $name) {
    if (ini_set("session.serialize_handler", $name) === false) exit(1);
}
if (extension_loaded("ds")) exit(1);'
"$gphp" run -ext "$modules" -m > ../modules
grep -qx 'igbinary' ../modules
test "$("$gphp" run -ext "$modules" -r 'echo phpversion("redis");')" = '6.4.0'
"$gphp" run -ext "$modules" -l index.php | grep -q 'No syntax errors'
test "$(printf '%s' '<?php echo phpversion("ds");' | "$gphp" run -ext "$modules" -)" = '2.0.0'
test "$("$gphp" run -ext "$modules" index.php)" = 'ok'
"$gphp" build -ext "$modules" -o ../cli index.php
"$gphp" test -ext "$modules" -c -o ../suite index.php
"$gphp" http build -ext "$modules" -readonly -o ../server index.php
cd ..
rm -r app
test "$(./cli)" = 'ok'
./suite
"$gphp" licenses -binary ./cli > notices
grep -Fq 'Native extension SDK' notices
grep -Fq 'redis-6.4.0.tgz/LICENSE' notices
grep -Fq 'brotli-0.21.1.tgz/brotli/LICENSE' notices
addr=127.0.0.1:${PORT:-18417}
./server -addr "$addr" >server.log 2>&1 &
server=$!
sleep 1
kill -0 "$server"
for i in 1 2 3 4; do
    test "$(curl -fsS --max-time 20 "http://$addr/")" = 'ok' || { cat server.log >&2; exit 1; }
done
echo 'PECL checks passed'
