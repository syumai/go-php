# The gphp command

Inspired by [go-perl's gperl](https://github.com/goccy/go-perl), gphp runs a
project from disk and builds a standalone executable from the same entry point.
Install the CLI and try the [sample application](../examples/shop) from this checkout.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
```

```sh
gphp version
gphp run examples/shop/public/index.php Ada   # Hello, Ada!
gphp build -o hello examples/shop/public/index.php
./hello Grace                                # Hello, Grace!

gphp run -timeout 5s examples/shop/public/index.php Ada
gphp run -r 'echo PHP_VERSION, PHP_EOL;'
gphp run -r 'echo collator_create("sv_SE")->compare("Ö", "Z");'
echo '<?php echo 42;' | gphp run -
GOOS=linux GOARCH=amd64 gphp build -o hello-linux examples/shop/public/index.php
```

The nearest composer.json sets the application root. Without one, gphp uses
the script's directory, or its parent for a public/ entry point. Set
`-root ./project` to override it. The script argument is relative to your shell.
The mounted root is PHP's working directory, `/`. The CLI inherits the environment
and supports positional arguments, standard streams and integer exit codes.
Use `-timeout` to limit script execution. By default there is no deadline.

When a project has composer.json and composer.lock but no vendor/ directory,
script, HTTP, build, test and image commands install locked dependencies
before starting. Existing vendor/ trees are preserved. Run `gphp mod download`
explicitly after changing the lock or to select `--no-dev` or platform flags.
Use `-no-sync` to disable installation. Inline code, standard input and
syntax checks do not install dependencies.

```sh
gphp run -m
gphp run -v
gphp run -l examples/shop/public/index.php
gphp run -f examples/shop/public/index.php -- Ada
```

The syntax check uses PHP's parser without executing the file.
The supported CLI switches are listed in `gphp run -h`.

Builds use the Go toolchain and the installed gphp module version. From a
checkout, use `make gphp` or set GPHP_MODULE_DIR to the checkout's absolute path.
The executable embeds a compressed project tree including vendor/, templates
and assets. It needs no PHP, Composer, Go or source directory at runtime.
Each request expands the archive into a fresh writable memory filesystem.
Use disk mode for persistent writes.
For a read-only HTTP application, use `gphp http build -readonly` or
`gphp http run -readonly`. This snapshots files once at server startup.
Restart to pick up changes.

**Check the application root before sharing a build.** Files are recoverable
from the binary. The packager skips the output file, .git, .ssh, node_modules,
.env*, auth.json, `*.key`, `*.pem` and .gphpignore. Symlinks and special files
are rejected. Add exclusions to .gphpignore using one root-relative Go
`path.Match` pattern per line. A matching directory excludes its entire tree.
Lines starting with # are comments. For example:

```text
storage/logs
config/local.php
tests/*.json
```

## Packagist compatibility

[Package results](../compatibility/RESULTS.md) cover 75 library operations
in source form and in a standalone test binary. Run `make packagist` to
check both with the current gphp source. `make compatibility` also compares
selected upstream suites and CLI tools with native PHP.
See [test scope and regression checks](../compatibility/README.md).

## Composer and tests

Run these commands in the project directory. No global Composer or system
PHP installation is required.

```sh
gphp mod download --locked --no-dev
gphp get psr/log@3.0.2
gphp mod tidy
gphp clean -modcache
```

**Locked installs.** With composer.json and composer.lock, `gphp mod download`
and `gphp mod download --locked` use the same installer. Go fetches public
GitHub ZIPs pinned to commits and extracts them in a staging directory.
The embedded interpreter generates PSR-4, PSR-0, classmap and file autoload
maps, installed-package metadata and PHP bin launchers. The first install
fetches SHA-256-pinned ClassLoader.php, InstalledVersions.php and their MIT
license from Composer 2.11.4 for runtime compatibility. It never fetches or
runs the Composer PHAR. Subsequent installs can use the local cache.
`--no-dev` omits development packages and root development autoload rules.

The installer checks the manifest hash, required packages, PHP version and
extension presence. It assumes a trusted, already resolved lockfile. It
does not solve package constraints, check extension versions, run plugins
or scripts, or perform a security audit. Only skip a platform check with
`--ignore-platform-req=ext-name` if the application can run without it.
Move an existing unmanaged or locally edited vendor/ aside before installing.
For custom vendor paths, more complex platform constraints or an existing
Composer installation tree, use `gphp mod download --composer` to run the
pinned PHAR with scripts and plugins disabled. The same ZIP restrictions apply.

**Resolution.** `gphp get package[@version]` and `gphp mod tidy` use a
SHA-256-pinned Composer 2.11.4 PHAR under gphp to update the manifest and
lockfile, then use the locked installer. Only the resolver has a Go binding
for public Packagist metadata. Private repositories and VCS checkouts
require a separate package manager. `gphp clean -modcache` removes only
gphp's package cache. Both `name@version` and Composer-style `name:version` are accepted.

```sh
gphp test -root examples/shop -v -j 2
gphp test -root examples/shop -c -o shop.test
./shop.test -v
```

Test paths are relative to -root (default current directory). Pass scripts
explicitly or discover `*Test.php`, `*.test.php` and `test_*.php` in tests/.
Each file runs as a standalone script. A nonzero exit fails the test.
For a framework runner, use its PHP entry point, e.g. `gphp run vendor/bin/phpunit`
if its required extensions are available.

## HTTP and container builds

```sh
gphp http run -addr localhost:8080 examples/shop/public/index.php
# In another shell
curl 'http://localhost:8080/?name=Ada'

gphp http build -o server examples/shop/public/index.php
./server -addr localhost:8081

gphp image build -t hello:local examples/shop/public/index.php
docker run --rm hello:local Grace
gphp image build -http -t hello-web:local examples/shop/public/index.php
docker run --rm -p 8080:8080 hello-web:local
```

The experimental HTTP server routes every request to the front controller.
It maps query strings, URL-encoded forms (up to 2 MiB), cookies and request
headers to PHP and returns status, headers and output. Serve static files
separately. Multipart file parsing and response streaming are unsupported.
Image builds use Docker and a non-root scratch image for Linux amd64 or arm64.
Use -push to publish to a registry.

## Generating distribution notices

Run these commands from the go-php checkout with `gphp` on your PATH.
The first command reports on `gphp` itself. The remaining commands build
the sample application and inspect its executable.

```sh
gphp licenses > runtime-notices.txt
gphp build -root examples/shop -o hello examples/shop/public/index.php
gphp licenses -binary ./hello > THIRD-PARTY-NOTICES.txt
gphp licenses -strict -binary ./hello > checked-notices.txt
```

The final command exits with status 1 for this example. The sample relies
on the repository's [MIT license](../LICENSE), which sits outside the
packaged `examples/shop` tree. The report flags the missing application
license at the archive root. For your own application, include the
applicable license at its root and review each `REVIEW` entry.

Use the same gphp version as the builder. The command reads Go build
information and the marked application ZIP without executing the target.
It includes interpreter notices, license and notice files in the packaged
tree, and Composer packages located via `installed.json`. Excluded files
and dependencies present only in `composer.lock` are omitted. Other versioned
Go modules use top-level notices from the local module cache. Set
`-modcache` to override its location. Missing texts and local replacements
require review. Use `-strict` to fail after printing unresolved items.

The scratch image built by `gphp image build` includes the report at
`/THIRD-PARTY-NOTICES.txt`. Older gphp archives without the marker
require rebuilding. For custom Go hosts, inspect embedded assets separately. Fonts, data, nested library
terms, container layers and custom licenses need manual review. The
report cannot decide license compatibility or satisfy relinking duties.
Library callers can read `php.DistributionFiles()` for runtime notices.

Review the [distribution checklist](../DISTRIBUTION.md) for source delivery,
relinking and license notices. A successful strict check only means the
scanner reported no unresolved items.

## PECL extensions

The optional `-pecl` profile selects the full PHP runtime plus six
statically registered Zend modules. The PHP sources and PECL release
archives are compiled together for WASI before wasm2go translates the
reactor. The build supplies compatibility headers for PHP 8.6 and
verifies the extracted packages byte-for-byte against their archives.
The profile uses no host-native extension loader.

| Extension | Version | Checked behavior |
| --- | --- | --- |
| igbinary | 3.2.17RC1 | Binary serialization including embedded NULs |
| msgpack | 3.0.1 | Packing and unpacking arrays |
| ds | 2.0.0 | Map and Set operations |
| redis | 6.4.0 | Offline client options, key prefixes and serialization |
| brotli | 0.21.1 | Compression and decompression |
| timezonedb | 2026.6 | Timezone database version and date conversion |

```sh
gphp run -pecl -m
gphp run -pecl -r 'var_dump(extension_loaded("redis"));'
gphp test -pecl
gphp build -pecl -o app script.php
gphp http build -pecl -o server public/index.php
gphp licenses -binary ./app > THIRD-PARTY-NOTICES.txt
```

The entire set is selected together. The runtime includes the ordinary
PHP extensions. The first invocation downloads and compiles a pinned
[PECL translation](https://github.com/syumai/phpwasm2go/tree/v0.2.1-pecl.1)
through Go. Run commands build a temporary launcher. The flag is
incompatible with `-purego` and takes precedence over GPHP_RUNTIME_DIR.
For local source builds use the [build and upstream test instructions](https://github.com/syumai/php-wasm/tree/main/pecl)
and omit `-pecl`.

This profile is experimental. The [upstream results](https://github.com/syumai/php-wasm/tree/main/pecl#upstream-results)
include Wasm traps in three msgpack cases and incorrect results for
some incremental decoding and large integer inputs.

Redis server connections, network commands and Redis-backed session
storage are unavailable. The profile uses an igbinary release candidate.
PECL support is limited to the pinned packages. The lightweight
`gphp ext build` SDK remains a separate path for custom C extensions.
Use the build machine's Go module cache for notices. The default release
attestation does not cover this prerelease.

## Building C extensions

Use [gphp ext](../ext) to compile an SDK-compatible C file and optional
static libraries. Pass the resulting directory with `-ext` on run,
test or build commands. See the [two-extension example](../examples/ext).
Native linking and loading run trusted code with host privileges.

## Pure Go extensions

Use one build flag to replace the entire optional extension set.

```sh
gphp build -purego -o hello script.php
gphp http build -purego -readonly -o server public/index.php
gphp test -c -purego -o suite
gphp image build -purego -http -t demo:local public/index.php
```

The flag applies to the packaged program. The builder and `gphp run`
continue to use the full interpreter. The builder pins the version and
checksum of [phpwasm2go core](https://github.com/syumai/phpwasm2go/tree/v0.2.1-core.1).
It ignores `GPHP_RUNTIME_DIR` for this profile. A missing core module
fails the build. The core prerelease has a checksum manifest and is
separate from the signed full release.

PHP and mandatory modules (date, hash, JSON, Lexbor, PCRE, random,
Reflection, SPL, standard and URI) are still translated from C.
The [core build](https://github.com/syumai/php-wasm/blob/main/core.sh)
checks that list. The optional native implementations are absent. The
[compatibility functions](../internal/purego/functions.php) call Go
through a per-interpreter binding. Test `defined('GPHP_PUREGO')` for
the profile and `function_exists()` for individual functions.
`extension_loaded()` and Composer platform checks still see missing
extensions. Test the actual executable with your dependencies.

| API family | Supported subset |
| --- | --- |
| ctype | ASCII character classification on strings |
| mbstring | UTF-8 validation, length, substring, search, count and simple case mapping |
| iconv | UTF-8, UTF-16LE/BE, ASCII and Latin-1 conversion, UTF-8 string operations |
| BCMath | Add, subtract, multiply, divide, remainder and compare with explicit scale |
| GMP | Decimal arithmetic functions, conversion, comparison, powers, factorial and unsigned big-endian import/export. PHP operator overloading is unavailable |
| zlib | One-shot gzip, zlib and raw DEFLATE compression and decompression |
| ZipArchive | Create, update and read small archives with regular files. No extraction, encryption or streams |
| fileinfo | MIME type detection using Go's HTTP content sniffing. Results can differ from libmagic |
| GD | Truecolor RGB pixel access, PNG/JPEG output and decoding from strings |
| OpenSSL | Random bytes, SHA-256/384/512 digest, AES-128/192/256-GCM with exact key size, 12-byte IV and 16-byte tag |

Unsupported features include PDO, SQLite, XML/DOM, intl, FreeType,
Argon2, sessions, PHAR and OpenSSL certificates. There is no fallback
to an optional C extension. Compatibility functions have narrower
signatures and error behavior than their PHP counterparts. Unsupported
operations can fail, return false or throw an exception.

The Go handlers accept bytes and scalars. File I/O stays in the PHP
guest. The HTTP program uses the guest temporary directory. Input
payloads and decompressed data are capped at 4 MiB per call. Encoding
overhead reduces usable ZIP capacity. ZIP archives allow up to 256
entries. Raster operations allow 524,288 pixels and 8,192 per side.
These limits do not cap aggregate CPU, memory or output across calls.
The flag does not guarantee isolation. The program still inherits
environment variables. Restrict secrets, filesystem access and process
resources independently before running untrusted code.

From a checkout, run `make gphp && sh scripts/test-purego.sh` to verify
the extension allowlist, sample operations, CLI, standalone tests, HTTP
requests and distribution notices. Use the same Go module cache for
`gphp licenses -binary ./hello` or pass `-modcache` with the cache path.
