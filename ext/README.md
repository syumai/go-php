# C extensions for gphp

The extension SDK follows [gperl's XS model](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/xs).
Build an extension once, then link its entry table into one or more
applications. A PHP installation and phpize are unnecessary.

## Build and run

From the [example directory](../examples/ext), use a host C compiler
and build into a new directory. The default links native code into the
application. Only use trusted sources. For separate linear memory, see
[WASI extensions](#wasi-extensions) below.

```sh
gphp ext build -o demo.gphpext demo.c
gphp run -ext demo.gphpext index.php
gphp build -ext demo.gphpext -o hello index.php
./hello
```

You can pass a C file directly, for example `gphp run -ext demo.c index.php`.
Use prebuilt packages to avoid repeating the C compilation and translation.
Repeat `-ext` for additional packages. It works with script files,
`test`, `test -c`, `http run`, `http build` and Wasm-based `image build`.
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

## WASI extensions

Set `WASI_SDK_PATH` to the WASI SDK root. The first build fetches
wasm2go v0.9.1 using the Go toolchain.

```sh
gphp ext build -wasm -o isolated demo.c
gphp build -ext isolated -o hello-wasi index.php
```

This produces a reusable Go package with separate memory per interpreter.
It also supports cross-compilation and scratch images. Unset the retired
`GPHPNATIVE=wasm` environment variable and pass `-wasm` at extension
build time. Existing Wasm packages continue to work. Passing a C file
directly to `-ext` now builds native code.

The Wasm backend limits
linear memory to 16 MiB and supplies a step budget for each invocation.
Only compile trusted build inputs.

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
Set `WASI_SDK_PATH` to include WASI tests and `ZLIB_WASI` to a WASI zlib installation to include
the compression example. Review the extension and archive licenses
separately. The binary notice report flags this review.
