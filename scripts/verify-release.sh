#!/bin/sh
# Check both sides of the Wasmify interface without a generator checkout.
set -eu
repo=syumai/php-wasm
version=$1
tmp=$(mktemp -d)
bundle=$tmp/php_wasm2go.sigstore.json
trap 'rm -r "$tmp"' EXIT
curl -fsSL --retry 3 --proto '=https' --tlsv1.2 \
    "https://github.com/$repo/releases/download/$version/php_wasm2go.sigstore.json" -o "$bundle"

verify_subject() {
    GH_TOKEN= GITHUB_TOKEN= gh attestation verify "$1" --bundle "$bundle" \
        --repo "$repo" --signer-workflow "$repo/.github/workflows/release.yml" \
        --source-ref "refs/tags/$version"
}

go mod download github.com/syumai/phpwasm2go
runtime=$(go list -m -f '{{.Dir}}' github.com/syumai/phpwasm2go)
test -n "$runtime"
verify_subject internal/php.go
verify_subject "$runtime/php_wasm2go.sha256"
cmp php-wasi.sha256 "$runtime/php-wasi.sha256"
(cd "$runtime" && shasum -a 256 -c php_wasm2go.sha256 >/dev/null)
