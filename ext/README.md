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
`test`, `test -c`, `http run` and `http build`. Scratch images support guest modules only.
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

Use `gphp ext list` to see native and guest releases. This section covers native modules. Both distribution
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
| `pecl:base58@1.0.2` | — | base58_encode, base58_decode (up to 4096 input bytes) |
| `pecl:stem@1.5.1` | — | stem, stem_porter and stem_enabled (original Porter only, up to 4096 input bytes) |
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

The native modules appear in `extension_loaded()`, `phpversion()` and
Reflection. UUID registers integer constants through its original MINIT
function. LZF stream filters and phpinfo table callbacks remain unavailable.
See the [other six modules](../docs/gphp.md#pecl-extensions) for extensions
that require guest-owned object state or session handlers. They can be
combined with either native mode in the same process.

For your own trusted SDK-compatible source directory, use
`gphp ext build -o demo.gphpext ./src`. The builder looks for
`composer.json` with type `php-ext` and `php-ext.extension-name`, then
falls back to PECL `package.xml` when the JSON file is absent. Supply a
single `<extension-name>.c` file at the package root. This path uses
the standard SDK and does not run install scripts or apply release
recipes. Other PHP extensions require additional build and ABI support.

Run `make gphp && sh scripts/test-native-packages.sh` with Python 3.9+
and network access to test both channels and modes. It checks SKIPIF, FILE
and EXPECT for eight upstream fixtures.

## SDK v3

Run `gphp ext sdk DIR` to inspect the [header](sdk/include/php.h)
and [entry adapter](sdk/entry.c) shipped with the CLI. Each translation
unit declares functions with `PHP_FUNCTION`, lists them in a
`zend_function_entry` array and exposes a `zend_module_entry` with
`ZEND_GET_MODULE`. The [demo](../examples/ext/demo.c) illustrates the
supported source subset. Extra include paths use repeated `-I DIR`
flags. Pass static archives for the selected target after the C file.

A native MINIT function may register integer constants and classes
with public static methods using `REGISTER_LONG_CONSTANT`,
`INIT_CLASS_ENTRY`, `PHP_ME` and `zend_register_internal_class`.
The native adapter initializes once per process. Each PHP interpreter
gets its own Zend registrations. The interpreter suspends PHP execution
during the `gphp.invoke` import. The adapter borrows the current linear
memory for that call. The [memory header](sdk/include/gphp_memory.h) resolves
wasm32 offsets against this view, including the PHP call arguments and
return zval. Never retain a pointer across calls or reenter PHP.
Both native modes can access host memory and system resources. The
Wasm sandbox does not isolate native code.

- Use `Z_PARAM_STR` and `ZSTR_VAL` to read a guest string without copying it.
- Use `Z_PARAM_ARRAY_HT`, `ZEND_HASH_FOREACH_VAL`,
  `ZEND_HASH_FOREACH_KEY_VAL`, `zend_hash_str_find` and `zend_hash_index_find`
  to inspect packed and mixed arrays. Treat strings and arrays as read-only.
- Use `ZEND_ARG_INFO(1, name)` and `Z_PARAM_ZVAL` for a reference. Only
  update uncounted scalar values of the same type. The SDK does not
  perform reference counting, copy-on-write or typed property checks.
- Scalar return macros write directly into PHP's return slot. For strings
  the guest allocates the final PHP value from a 64 KiB scratch buffer
  (65,535 payload bytes). Input strings have no such limit.

The SDK accepts up to 32 positional arguments. Signatures are variadic
with fixed positions through the last reference. Object instances,
request and shutdown hooks and arbitrary phpize-built shared libraries
remain unsupported. Rebuild precompiled v1 and v2 native packages with
`gphp ext build` before using this ABI.

To embed the SDK from Go, select its runtime in the application's main
module and import your generated native package.

```sh
go mod edit -replace=github.com/syumai/phpwasm2go=github.com/syumai/phpwasm2go@v0.2.1-sdk.2
go mod tidy
```

Pass `php.Config{Extensions: []ext.Factory{demo.Open, ext.Builtin("ds")}}`.
Use the module name without a channel prefix. The default runtime has
no extension registration bridge. The CLI selects the SDK automatically.

Run `make gphp && sh scripts/test-ext.sh` from the repository root.
Set `ZLIB_PREFIX` to a native zlib installation with a static archive
to include the compression example. Review the extension and archive
licenses separately. The binary notice report flags this review.
