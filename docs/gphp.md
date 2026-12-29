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

## FastCGI

Run a fixed PHP front controller behind Nginx. Both `fcgi` and
`fastcgi` select the FastCGI responder. The default listener is
`127.0.0.1:9000`. Keep it private to the web server.

```sh
gphp fcgi run -readonly examples/shop/public/index.php
```

Add this location to an Nginx server block and request `/?name=Ada`
through Nginx. The application returns `Hello, Ada!`.

```nginx
location / {
    include fastcgi_params;
    fastcgi_pass 127.0.0.1:9000;
}
```

Stop the development worker before starting the executable on the same
port. Use one of the following listener configurations.

```sh
gphp fcgi build -o worker examples/shop/public/index.php
./worker -addr 127.0.0.1:9000
# Or use a socket in a directory accessible to the proxy
./worker -addr unix:/run/gphp/app.sock
```

For the Unix socket, set `fastcgi_pass unix:/run/gphp/app.sock;`.
A process manager that passes a listening socket on file descriptor 0
can start `./worker -addr stdin`. To build a container listening on
port 9000, use `gphp image build -fcgi -t shop:local examples/shop/public/index.php`.
Connect it to the proxy's private container network.

The responder uses the same request limits, `-root`, `-readonly` and
`-ext` options as the HTTP server. Each request gets a fresh interpreter.
Send the complete request URI including its query string in `REQUEST_URI`.
The application controls the script and document root. FastCGI parameters
such as `SCRIPT_FILENAME` cannot select another PHP file. Serve static
files separately. This mode does not provide PHP-FPM pool management,
the FPM SAPI or `fastcgi_finish_request()`.

Run `make test-fcgi` with Python 3 and `cgi-fcgi` installed (Homebrew
`fcgi` or Debian `libfcgi-bin`) to test all three listener modes.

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

The `-ext` flag selects individual modules. These six use the Zend
implementation inside the guest. The PHP sources and PECL release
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
gphp ext list
gphp run -ext pecl:ds@2.0.0 -m
gphp run -ext pecl:redis -r 'var_dump(extension_loaded("redis"));'
gphp test -ext pecl:igbinary,pecl:msgpack
gphp build -ext pecl:ds -ext pecl:timezonedb -o app script.php
gphp http build -ext pecl:brotli -o server public/index.php
gphp licenses -binary ./app > THIRD-PARTY-NOTICES.txt
```

To migrate from the retired `-pecl` flag, select the extensions the
application needs. The full previous set is available with
`-ext pecl:igbinary,pecl:msgpack,pecl:ds,pecl:redis,pecl:brotli,pecl:timezonedb`.
For these six packages `gphp ext build` creates a portable selection
manifest. No native compiler is needed. The guest still contains all six
implementations and registers only the selected modules at startup.
`GPHPNATIVE` applies to native SDK packages only.

With any extension selected, the first invocation downloads and compiles
the [SDK runtime](https://github.com/syumai/phpwasm2go/tree/v0.2.1-sdk.2).
Run commands build a temporary launcher. Without extensions the default
runtime stays unchanged. A local SDK build can override the module
through `GPHP_RUNTIME_DIR`. See the [build instructions](https://github.com/syumai/php-wasm/tree/main/pecl).

This profile is experimental. The [upstream results](https://github.com/syumai/php-wasm/tree/main/pecl#upstream-results)
include Wasm traps in three msgpack cases and incorrect results for
some incremental decoding and large integer inputs.

Redis server connections, network commands and Redis-backed session
storage are unavailable. The profile uses an igbinary release candidate.
The bundled profile is limited to the pinned modules. For UUID and LZF
use the [native PECL and PIE build](../ext#pecl-and-pie-packages).
Use the build machine's Go module cache for notices. The default release
attestation does not cover this prerelease.

## Building C extensions

Use [gphp ext](../ext) to compile an SDK-compatible C file and optional
static libraries. Pass the resulting directory with `-ext` on run,
test or build commands. See the [two-extension example](../examples/ext).
Native linking and loading run trusted code with host privileges.

Run `gphp ext list` for supported source packages. Pass a selector
directly with `-ext` or build it once with `gphp ext build`.

```sh
gphp run -ext pie:pecl/uuid -r 'echo uuid_create(), PHP_EOL;'
GPHPNATIVE=load gphp ext build -o lzf pecl:lzf
gphp build -ext lzf -o app app.php
```

The default `GPHPNATIVE=link` links a trusted native extension with cgo.
`GPHPNATIVE=load` embeds a shared library. Both run inside the host
process and can access its resources.
Scratch images support the six guest modules only.

### Migrating existing builds

- The SDK no longer accepts `-wasm`, `GPHPNATIVE=wasm` or prebuilt Wasm
  extension packages. Only rebuild trusted extensions for the host.
  Native code shares the host process and its privileges. The PHP runtime
  and the selected guest modules continue to use the WASI translation.
- The former `-purego` option and its limited PHP function replacements
  have been removed. Ordinary builds and guest modules use a translated
  WASI interpreter with cgo disabled when no native extensions are linked.
  They expose more PHP modules than the old core. Review that change if
  your deployment relied on particular modules being absent.
