#!/bin/sh
# Build a project, remove its source tree, then run the executables in isolation.
set -eu
gphp="$PWD/bin/gphp"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R examples/shop "$work/shop"
cd "$work/shop"
test "$("$gphp" run public/index.php Ada)" = "Hello, Ada!"
"$gphp" build -o ../hello public/index.php
"$gphp" test -c -o ../suite
cd ..
rm -rf shop
test "$(./hello Grace)" = "Hello, Grace!"
./suite -j 2
