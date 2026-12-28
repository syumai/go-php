#!/bin/sh
# Build the CLI under review. Never use a gphp or vendor tree from PATH.
set -eu
cd "$(dirname "$0")/.."
mode=${1:-packages}
case "$mode" in
    packages|packagist) mode=packages ;;
    full|compatibility) mode=full ;;
    tool-tests) mode=tools ;;
    *) echo "usage: $0 [packagist|tool-tests|compatibility]" >&2; exit 2 ;;
esac
rev=1095a346d60f4317e87e497bfc52cf1be9b92c10
work=$(mktemp -d)
work=$(cd "$work" && pwd -P)
trap 'rm -rf "$work"' EXIT
report="$PWD/bin/compatibility"
mkdir -p "$report"
export GPHP_MODULE_DIR="$PWD" GPHP="$work/gphp" CGO_ENABLED=0 GOWORK=off
go build -o "$GPHP" ./cmd/gphp
{
    echo "go-php $(git rev-parse HEAD)"
    if [ "$mode" != tools ]; then echo "go-php-examples $rev"; fi
    "$GPHP" version
    go version
    if [ "$mode" != packages ]; then php -v; fi
} > "$report/versions.txt"
cat "$report/versions.txt"
status=0
if [ "$mode" != packages ]; then
    python3 compatibility/tool_suites.py "$report" || status=$?
    if [ "$mode" = tools ]; then exit "$status"; fi
fi
git init -q "$work/src"
git -C "$work/src" fetch -q --depth=1 --no-tags https://github.com/syumai/go-php-examples.git "$rev"
git -C "$work/src" checkout -q "$rev" -- compatibility laravel
cd "$work/src/compatibility"
"$GPHP" mod download --locked --ignore-platform-req=ext-iconv --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-zip
python3 "$GPHP_MODULE_DIR/compatibility/packagist.py" "$PWD" "$report"
if [ "$mode" = packages ]; then exit 0; fi

(cd tools && "$GPHP" mod download --locked --ignore-platform-req=ext-iconv)
(cd phpunit9 && "$GPHP" mod download --locked)
(cd phpunit11 && "$GPHP" mod download --locked)
(cd ../laravel && "$GPHP" mod download --locked --ignore-platform-req=ext-iconv --ignore-platform-req=ext-fileinfo)
python3 -m unittest test_metrics
python3 fetch.py
rm RESULTS.md
python3 run.py || status=$?
if [ -f RESULTS.md ]; then cp RESULTS.md "$report/upstream.md"; fi
if [ -d logs ]; then cp -R logs "$report/"; fi
exit "$status"
