#!/bin/sh
# Build a project, remove its source tree, then run the executables in isolation.
set -eu
gphp=${GPHP:-"$PWD/bin/gphp"}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R examples/shop "$work/shop"
cd "$work/shop"
test "$("$gphp" run public/index.php Ada)" = "Hello, Ada!"
"$gphp" build -o ../hello public/index.php
"$gphp" test -isolate -readonly -timeout 10s
"$gphp" test -c -o ../suite
cd ..
rm -rf shop
test "$(./hello Grace)" = "Hello, Grace!"
./suite -j 2
"$gphp" licenses -binary ./hello > notices.txt
grep -q '===== LICENSE.icu =====' notices.txt
grep -q '===== LICENSE.gmp =====' notices.txt
grep -q 'REVIEW no application license file' notices.txt
if "$gphp" licenses -strict -binary ./hello > strict.txt 2> strict.err; then
    echo 'Missing application license was not reported' >&2
    exit 1
fi
cmp notices.txt strict.txt
./suite -readonly -run Greeting -timeout 10s | grep -q '1 tests, 0 failed'
if ./suite -run Missing; then
    echo 'Empty test selection succeeded' >&2
    exit 1
fi

./suite -isolate -run Greeting -timeout 10s | grep -q '1 tests, 0 failed'
mkdir tests
echo '<?php while (true) {}' > tests/ATest.php
echo '<?php echo "completed";' > tests/BTest.php
if "$gphp" test -isolate -timeout 2s >result 2>errors; then
    echo 'An isolated test failed to time out' >&2
    exit 1
fi
grep -q 'deadline exceeded' errors
grep -q '^ok tests/BTest.php' result
grep -q '2 tests, 1 failed' result
