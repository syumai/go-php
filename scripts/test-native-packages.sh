#!/bin/sh
# Run each native extension through both distribution channels and both modes.
set -eu
cd "$(dirname "$0")/.."
gphp=${GPHP:-"$PWD/bin/gphp"}
fixtures=$PWD/scripts/native-fixtures.py
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
mkdir "$work/app"
cp examples/ext/packages.php "$work/app/"
cd "$work"
cat >app/check.php <<'PHP'
<?php
if (!extension_loaded('uuid') || !extension_loaded('lzf') ||
    phpversion('uuid') !== '1.3.0' || phpversion('lzf') !== '1.7.1' ||
    (new ReflectionFunction('uuid_create'))->getExtensionName() !== 'uuid' ||
    !uuid_is_valid(uuid_create(UUID_TYPE_RANDOM))) throw new Exception('Native registration failed');
try {
    uuid_create(999);
    throw new Exception('Expected ValueError');
} catch (ValueError $e) {}
$cases = glob(__DIR__.'/*.expect');
if (count($cases) !== 8) throw new RuntimeException('Missing fixtures');
foreach ($cases as $file) {
    ob_start();
    require substr($file, 0, -7).'.skip.php';
    if (trim(ob_get_contents()) !== '') throw new RuntimeException('Unexpected SKIPIF output');
    require substr($file, 0, -7).'.php';
    if (trim(ob_get_clean()) !== file_get_contents($file)) throw new RuntimeException($file);
}
require __DIR__.'/packages.php';
if (!uuid_is_null('00000000-0000-0000-0000-000000000000') || uuid_is_valid('invalid')) {
    throw new RuntimeException('UUID validation failed');
}
if (uuid_parse('61616161-6161-6161-6161-616161616161') !== str_repeat('a',16)) {
    throw new RuntimeException('UUID binary conversion failed');
}
$text = 'This is test of LZF extension';
$encoded = 'BFRoaXMgIAIUdGVzdCBvZiBMWkYgZXh0ZW5zaW9u';
if (base64_encode(lzf_compress($text)) !== $encoded ||
    lzf_decompress(base64_decode($encoded)) !== $text || lzf_optimized_for() !== 1) {
    throw new RuntimeException('LZF fixture mismatch');
}
PHP
for mode in link load; do
    for channel in pecl pie; do
        case "$channel" in
            pecl) prefix=pecl: ;;
            pie) prefix=pie:pecl/ ;;
        esac
        echo "$channel $mode"
        GPHPNATIVE=$mode "$gphp" ext build -o uuid "${prefix}uuid@1.3.0"
        GPHPNATIVE=$mode "$gphp" ext build -o lzf "${prefix}lzf@1.7.1"
        grep -q "\"Mode\":\"$mode\"" uuid/gphp-extension.json
        grep -q "\"Mode\":\"$mode\"" lzf/gphp-extension.json
        if [ "$mode-$channel" = link-pecl ]; then
            "$gphp" ext build -o base58 pecl:base58
            python3 "$fixtures" app
        fi
        "$gphp" build -ext uuid -ext lzf -o run app/check.php
        rm -r uuid lzf
        ./run
        "$gphp" licenses -binary ./run > notices
        grep -qx 'uuid 1.3.0' notices
        grep -qx 'lzf 1.7.1' notices
        grep -q '===== lib/LICENSE =====' notices
    done
done
for mode in link load; do
    GPHPNATIVE=$mode "$gphp" test -ext pecl:base58 -root base-tests -c -o b58 .
    ./b58 -v > base-results
    grep -q '^2 tests, 0 failed' base-results
    test "$(grep -c '^ok ' base-results)" = 2
    "$gphp" licenses -binary ./b58 > notices
    grep -q 'Luke Dashjr' notices
done
cat >app/stem.php <<'PHP'
<?php
if (phpversion('stem') !== '1.5.1' || !stem_enabled(STEM_PORTER) ||
    stem_enabled(STEM_FRENCH) || stem('RUNNING') !== 'run' ||
    stem_porter('cats') !== 'cat' || stem('caresses', STEM_PORTER) !== 'caress' ||
    stem('') !== '' || stem('cats', STEM_FRENCH) !== false) {
    throw new Exception('Porter stemmer mismatch');
}
PHP
for mode in link load; do
    GPHPNATIVE=$mode "$gphp" build -ext pecl:stem@1.5.1 -o stem-app app/stem.php
    ./stem-app
    "$gphp" licenses -binary ./stem-app > notices
    grep -qx 'stem 1.5.1' notices
    grep -q 'Jay Smith' notices
    grep -q 'Richard Boulton' notices
    echo "Stem $mode passed"
done
