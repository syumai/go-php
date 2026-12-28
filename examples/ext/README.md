# C extension example

Use a host C compiler on macOS or Linux. This example links trusted C code
into the host process by default.
Run the following commands here. Use a fresh build directory.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
mkdir -p build
gphp ext build -o build/demo demo.c
gphp run -ext build/demo index.php
gphp build -ext build/demo -o build/hello index.php
./build/hello
```

The standalone program prints `Hello, PHP!`. It checks a binary string
containing a NUL byte and a non-UTF-8 byte before printing the greeting.
Only the executable is needed after packaging.

## Add zlib

For the optional second extension, set `ZLIB_PREFIX` to a native zlib
installation containing `include/zlib.h` and `lib/libz.a` for the build
host. On macOS with Homebrew, for example, use
`export ZLIB_PREFIX="$(brew --prefix zlib)"` after installing zlib.

```sh
gphp ext build -I "$ZLIB_PREFIX/include" -o build/compress compress.c "$ZLIB_PREFIX/lib/libz.a"
gphp build -ext build/demo -ext build/compress -o build/combined compression.php
./build/combined
```

The second extension compresses data with zlib. PHP's built-in
`gzuncompress` verifies the result. See the [SDK guide](../../ext)
for native linking, trust boundaries and supported PHP APIs.
