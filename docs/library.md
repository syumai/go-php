# Go library

## Evaluate PHP

Like [go-perl](https://github.com/goccy/go-perl) and
[go-python](https://github.com/goccy/go-python), go-php gives each interpreter
its own state. Create one with `php.New(php.Config{})` and call `Close()` when
you finish. Variables, functions, classes and files survive across evaluations.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    php "github.com/syumai/go-php"
)

func main() {
    p, err := php.New(php.Config{})
    if err != nil {
        log.Fatal(err)
    }
    defer p.Close()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    for _, code := range []string{`$n = 40;`, `echo $n + 2;`} {
        r, err := p.Eval(ctx, code)
        if err != nil {
            log.Print(err)
            return
        }
        if r.Error != nil {
            log.Print(r.Error)
            return
        }
        fmt.Print(r.Stdout)
    }
    // Output: 42
}
```

Eval takes PHP statements without an opening tag. It captures the output of
that evaluation in `Result.Stdout` and `Result.Stderr`. For mixed PHP and HTML
in memory, use `p.Eval(ctx, "?>"+document)`. Use RunFile for PHP files.

## Run an application directory

```go
p, err := php.New(php.Config{
    Root: "examples/shop",
    Env: []string{"APP_ENV=development"},
    Stdout: os.Stdout,
    Stderr: os.Stderr,
})
if err != nil {
    return err
}
defer p.Close()
return p.RunFile(ctx, "public/index.php", []string{"Ada"}) // Hello, Ada!
```

RunFile shares state with Eval and writes output to the configured streams.
It sets `$argv` and `$argc` and executes the script with `require`. Namespaces,
strict types, relative includes, `__DIR__` and Composer autoloading work across
files. An uncaught PHP exception returns a `*php.PHPError`.

Root exposes a **writable** host directory. For an embedded application, use
FS to copy a tree into private, writable storage when creating the interpreter.

```go
//go:embed all:examples/shop
var project embed.FS

func openShop() (*php.PHP, error) {
    files, err := fs.Sub(project, "examples/shop")
    if err != nil {
        return nil, err
    }
    return php.New(php.Config{FS: files, Stdout: os.Stdout, Stderr: os.Stderr})
}
```

## Serve a front controller with net/http

`phphttp.Handler` accepts a configuration and starts a new interpreter for
every HTTP request. Concurrent requests share no PHP globals. This is also
the request adapter used by `gphp http`.

```go
cfg := php.Config{Root: "examples/shop"}
handler := phphttp.Handler(cfg, "public/index.php")
return http.ListenAndServe("127.0.0.1:8080", handler)
```

For a nested entry such as `wordpress/wp-admin/index.php`, set
`phphttp.Options{DocumentRoot: "wordpress"}` and call its Handler method.
The script sees `/wp-admin/index.php` as SCRIPT_NAME. Use Options.Setup
to bind request-local Go functions before execution.

The handler forwards query strings, URL-encoded forms, multipart text
fields, cookies and headers. Scalar and nested array uploads are available in `$_FILES`.
In the default runtime, PHP owns the upload registry.
Use `is_uploaded_file` to check a temporary path and `move_uploaded_file`
to consume it once. The guest removes unmoved files on normal shutdown.
Hosts that supply raw upload bodies can call `php.NewWithUploads` with up
to 20 byte slices. Read the resulting guest paths or PHP upload error
codes from `$__gphp_paths` before running application code. The HTTP
adapter consumes this array automatically and builds `$_FILES`.

Set `Options.Workers` to bound concurrent execution and admission. Set
`Options.Stream` for synchronous HTTP output. A slow reader holds its worker.
Read raw payloads including JSON from `php://input`. Bodies larger than 2 MiB
receive HTTP 413. See [HTTP limitations](gphp.md#http-and-container-builds).

## Share a read-only application across requests

```go
image, err := php.PrepareFS(ctx, os.DirFS("wordpress"))
if err != nil {
    return err
}
handler := phphttp.Handler(php.Config{Image: image}, "index.php")
```

Use `phphttp.Options{Workers: 4}.Handler(cfg, "index.php")` to limit
concurrent interpreters per handler. The library leaves concurrency
unlimited by default. A FastCGI request that finishes its response early
holds its slot until PHP finishes shutdown.

Prepare once and share the image across interpreters. Writes to the snapshot
fail, so use this for applications with immutable code and external storage.

## Interpreter memory

The first interpreter starts privately. On the next construction go-php
tries to save the generated module's static data in an unlinked temporary
file. Later interpreters map it copy-on-write. Each still initializes PHP,
WASI, the environment and extensions independently. The file stays open
for the process lifetime and can use about 55 MiB per process, including
each FPM child. This is separate from the application tree in `PrepareFS`.
If the host cannot create or map the image, startup uses private memory.
Set `GO_PHP_NO_SHARED_IMAGE=1` in the host process to disable sharing,
for example when temporary storage is scarce.

## Temporary files

PHP uses `/tmp` by default. If the application has no entry there, each
interpreter gets its own writable in-memory directory, including when using
a read-only image. Closing the interpreter discards these files. A file
rename across the temporary mount and the application root can fail with
EXDEV. Create a temporary file beside its destination for atomic replacement.

An existing application `tmp` entry keeps its original permissions and
storage. Set `TMPDIR` in Config.Env to choose another guest directory.
The CLI falls back to `/tmp` when the inherited TMPDIR path is missing
from the guest filesystem.

## Call Go from PHP

Bind exposes a Go function to subsequent Eval and RunFile calls.

```go
err := p.Bind("go_upper", func(ctx context.Context, args []php.Value) (php.Value, error) {
    if len(args) != 1 {
        return php.Value{}, errors.New("expected one string")
    }
    s, err := php.As[string](args[0])
    if err != nil {
        return php.Value{}, err
    }
    return php.ValueOf(strings.ToUpper(s)), nil
})
if err != nil {
    return err
}
result, err := p.Eval(ctx, `echo go_upper("hello");`)
// result.Stdout == "HELLO"
```

Each evaluation snapshots the bindings. Rebinding a name takes effect on the
next call. Use unique ASCII names that avoid PHP builtins and reserved words.
JSON-compatible values cross by copy. Go maps and structs return as PHP
objects. Callbacks should respect cancellation and must not call Call, Eval,
RunFile or Close on their own interpreter. Callback errors become catchable
PHP RuntimeException messages. Keep sensitive details out of them.
The bridge reserves `go_call`, `/go-request` and `/go-response`.

## Internationalization and arbitrary-precision integers

PHP loads ext-intl (ICU 76.1) and ext-gmp (GNU MP 6.3.0) automatically.
Collation, normalization, grapheme boundaries, transliteration, IDN,
locale-aware formatting and GMP arithmetic work without host libraries.
Specify the locale and time zone explicitly for reproducible results.

```php
echo (new NumberFormatter('de_DE', NumberFormatter::DECIMAL))->format(1234.5);
echo gmp_strval(gmp_init('18446744073709551616') + 42);
```

The former `-collation` switch and `phpintl.EnableCollation` are deprecated.
Collator now follows ICU's locale rules. The WASI module bundles ICU data,
so updates to host locale data do not affect it.

## Status and limits

- Calls on the same interpreter are serialized. For parallel work, create an
  interpreter per task. Synchronize shared streams.
- Eval reports PHP failures in `Result.Error`. Syntax errors allow another
  evaluation. An uncaught exception, fatal error, interrupted execution or
  output overflow ends the interpreter. Further calls return `php.ErrClosed`.
- Both Eval and RunFile return an error for explicit exits. Use
  `code, exited := php.ExitCode(err)` to recognize them, including `exit(0)`.
- Close interrupts a running evaluation. On an idle interpreter it runs
  shutdown functions with a 30-second timeout and sends their output to
  Config.Stdout and Config.Stderr. Repeated calls are safe.
- Source is limited to 16 MiB and cannot contain NUL. Combined output over
  8 MiB in one evaluation returns ErrOutputLimit. Linear memory is capped
  at 256 MiB per interpreter by default. Set `php.Config.MaxMemory` in bytes
  to change the cap. It must accommodate the runtime's initial memory and
  fit the wasm32 ceiling. This setting does not bound Go allocations,
  native extensions or aggregate process memory.
- The default WASI configuration exposes no host files or environment variables.
  PHP includes filter, mbstring (without mbregex), DOM, XML, SimpleXML,
  XMLReader, XMLWriter, Phar, session, zlib, BCMath, GD with PNG and FreeType support,
  intl, GMP, PDO SQLite and OpenSSL. WASI getrusage exposes
  emulated user and system time fields only.
  Fibers, OPcache, dynamic extensions, networking and subprocesses are unavailable.
  This experimental build has not been audited for running untrusted code.

## FreeType and Argon2

The interpreter embeds FreeType 2.15.0 and libargon2 (20190702).
GD can measure and draw text with imageftbbox() and imagettftext().
Supply a font file in the guest filesystem and pass its guest path to GD.
The runtime does not bundle fonts.

PHP's password API supports PASSWORD_ARGON2I and PASSWORD_ARGON2ID.
The single-threaded WASI build processes lanes sequentially, preserving
the requested parallelism parameter in the encoded hash.

## SQLite and OpenSSL

The interpreter embeds PDO SQLite (SQLite 3.55.0) and PHP's OpenSSL
extension ([OpenSSL 3.5.10](https://github.com/syumai/php-wasm/blob/main/distribution/licenses/LICENSE.openssl)). Both run without cgo or
system libraries. SQL statements, transactions and OpenSSL operations
work through the standard PHP APIs.

```php
$db = new PDO('sqlite::memory:');
$db->exec('CREATE TABLE posts (title TEXT)');
$db->prepare('INSERT INTO posts VALUES (?)')->execute(['Hello']);
echo $db->query('SELECT title FROM posts')->fetchColumn();
```

An in-memory database lives on its connection. For a file-backed database
set Config.Root to a writable directory and use a guest path such as
`sqlite:/posts.db`. See the [reopen test](../extensions_test.go).
HTTP requests use separate
interpreters. This build omits PDO MySQL, SQLite WAL, loadable SQLite
extensions and TLS socket transports. Use OpenSSL for in-process operations
such as signed data and Laravel cookie encryption.
