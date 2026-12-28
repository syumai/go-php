# C extensions for gphp

The extension SDK follows [gperl's XS model](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/xs).
Build an extension once, then link its entry table into one or more
applications. A PHP installation and phpize are unnecessary.

## Build and run

From the [example directory](../examples/ext), use a host C compiler
and build into a new directory. The default links native code into the
application. Only use trusted sources.

```sh
gphp ext build -o demo.gphpext demo.c
gphp run -ext demo.gphpext index.php
gphp build -ext demo.gphpext -o hello index.php
./hello
```

You can pass a C file directly, for example `gphp run -ext demo.c index.php`.
Use prebuilt packages to avoid repeating C compilation.
Repeat `-ext` for additional packages. It works with script files,
inline code (`-r`), standard input,
`test`, `test -c`, `http run` and `http build`. The scratch images created by
`gphp image build` do not support `-ext`.
The run commands compile a temporary launcher and use the application on disk.
Standalone builds embed the PHP application and omit directories containing
`gphp-extension.json`. Keep build outputs outside the application root or
exclude them in .gphpignore.

## Native extensions

Set `GPHPNATIVE` when compiling the extension. A prebuilt directory
already records its backend. The application builder preserves that choice.

| GPHPNATIVE | Build output | Execution |
| --- | --- | --- |
| `link` (default) | Relocatable object exporting one entry point | Linked with cgo into the executable |
| `load` | Shared library embedded in the executable | Extracted to a private temporary directory, loaded once with purego and unlinked |

```sh
GPHPNATIVE=link gphp ext build -o linked demo.c
GPHPNATIVE=load gphp ext build -o shared demo.c
gphp build -ext linked -o hello-linked index.php
gphp build -ext shared -o hello-shared index.php
```

Native builds target the build host on macOS or Linux. Use `CC` to
select the C compiler. Static object packaging also needs ld and, on
Linux, objcopy. Linking the extension into the executable can still
leave system library dependencies. The load backend requires a working
dynamic loader and an executable temporary filesystem.

**Native extensions have the host process's privileges.** Native
globals persist across requests. Calls through each native adapter are
serialized. Never retain argument pointers. Treat sources, libraries and
prebuilt packages as trusted build inputs. Prebuilt packages contain Go
code that is compiled into your application.

## PECL and PIE packages

Use `gphp ext list` to see the pinned releases. Both distribution
channels use the same native build pipeline. The first column uses
[PECL](https://pecl.php.net/) release archives. The second uses the
Packagist distribution of a [PIE](https://github.com/php/pie) package.
The builder fetches the locked URL, checks SHA-256, validates `package.xml`
or `composer.json`, and compiles the original C sources with a
[compatibility header](../internal/gphp/adapters/package.h). It needs
no system PHP, PECL, PIE, Composer or phpize. See the
[release table](../internal/gphp/packages.go) for exact revisions.

| PECL input | PIE input | Exposed functions |
| --- | --- | --- |
| `pecl:lzf@1.7.1` | `pie:pecl/lzf@1.7.1` | lzf_compress, lzf_decompress, lzf_optimized_for |
| `pecl:uuid@1.3.0` | `pie:pecl/uuid@1.3.0` | uuid_create, uuid_is_valid, uuid_compare, uuid_is_null, uuid_parse, uuid_unparse, uuid_mac |

Omit the version to use the pinned release. Unknown names and other
versions fail before compilation. Use the macOS SDK or install libuuid
headers on Linux (e.g. `uuid-dev` on Debian). Linux programs using UUID
also need the system libuuid shared library even in link mode.
LZF uses the bundled C library.

```sh
gphp ext list
gphp run -ext pie:pecl/uuid -r 'echo uuid_create(), PHP_EOL;'
GPHPNATIVE=link gphp ext build -o uuid pie:pecl/uuid@1.3.0
GPHPNATIVE=load gphp ext build -o lzf pecl:lzf@1.7.1
gphp build -ext uuid -ext lzf -o check examples/ext/packages.php
./check
gphp licenses -binary ./check > notices.txt
```

Run the example above from the repository root. A direct selector in
`-ext` downloads and builds the package each time. Keep the output of
`ext build` to reuse the package offline with a populated Go module cache.
Each package directory includes `THIRD_PARTY_NOTICES`. Standalone
applications carry those notices in the application archive.

Only the scalar APIs in the table are available. Check functions with
`function_exists`. The adapter omits module hooks, UUID constants, LZF
stream filters and Zend error reporting. Invalid arguments can produce
a RuntimeException. The [bundled PECL profile](../docs/gphp.md#pecl-extensions)
runs a different set of extensions as Zend modules with their lifecycle
and class registrations. `GPHPNATIVE` controls only native compilation.

For your own trusted SDK-compatible source directory, use
`gphp ext build -o demo.gphpext ./src`. The builder looks for
`composer.json` with type `php-ext` and `php-ext.extension-name`, then
falls back to PECL `package.xml` when the JSON file is absent. Supply a
single `<extension-name>.c` file at the package root. This path uses
the standard SDK and does not run install scripts or apply release
recipes. Other Zend extensions require additional build and ABI support.

Run `make gphp && sh scripts/test-native-packages.sh` with Python 3.9+
and network access to test both channels and modes. It runs the FILE
sections of eight upstream fixtures against their EXPECT output.
The SDK exposes wrappers, so the full PHPT module checks do not apply.

## SDK v1

Run `gphp ext sdk DIR` to inspect the [header](sdk/include/php.h)
and [entry adapter](sdk/entry.c) shipped with the CLI. Each translation
unit declares functions with `PHP_FUNCTION`, lists them in a
`zend_function_entry` array and exposes a `zend_module_entry` with
`ZEND_GET_MODULE`. The [demo](../examples/ext/demo.c) illustrates the
supported source subset. Extra include paths use repeated `-I DIR`
flags. Pass static archives for the selected target after the C file.

The SDK copies strings and integers through a length-prefixed frame.
It supports up to 32 positional arguments, 64 KiB per request and
response including framing, and string, integer, boolean or null returns.
Use unique global function names. Functions are PHP wrappers visible to
`function_exists`. They are not registered as Zend modules with
`extension_loaded`. This initial subset does not load existing PHP .so
binaries or implement the complete Zend API. Classes, resources, zvals,
by-reference arguments, module lifecycle hooks and phpize build scripts
are unsupported. The default built-in extensions are unchanged.

To use a generated package directly in a Go module, import it and
pass its factory through `php.Config{Extensions: []ext.Factory{demo.Open}}`
where `ext` is `github.com/syumai/go-php/ext`. Each PHP interpreter owns
the resulting instances and releases them on close.

Run `make gphp && sh scripts/test-ext.sh` from the repository root.
Set `ZLIB_PREFIX` to a native zlib installation with a static archive
to include the compression example. Review the extension and archive
licenses separately. The binary notice report flags this review.
