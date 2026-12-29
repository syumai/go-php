# How gphp runs an application

[Library](library.md) · [CLI](gphp.md) · [Comparison and work list](roadmap.md) · [Measurements](benchmarks.md#interpreter-startup-and-test-fixtures)

This walkthrough follows the same questions as the gperl architecture
guide for [go-perl 9846956](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed).
The PHP sources in an application remain PHP. The interpreter is compiled
ahead of time by [php-wasm](https://github.com/syumai/php-wasm) and
[phpwasm2go](https://github.com/syumai/phpwasm2go). The library links the
generated Go packages. Only the build tools need the PHP C source.

```mermaid
flowchart TD
    cli[cmd/gphp] --> flags[internal/gphp]
    flags --> inline[Inline code, stdin or lint]
    flags --> project[resolveProject]
    project --> sync[internal/mod.Sync]
    sync --> disk[Run from disk]
    sync --> pack[Go build with app.zip]
    sync --> runner[Temporary extension runner]
    pack --> oci[internal/oci]
    pack --> app[internal/app.Spec]
    disk --> app
    runner --> app
    inline --> app
    app --> script[Script or test]
    app --> server[HTTP or FPM child]
    server --> handler[phphttp]
    handler --> lib[php.New]
    script --> lib
    lib --> reactor[internal.Reactor]
    reactor --> engine[phpwasm2go]
    engine --> wasi[WASI files and streams]
    engine --> sdk[Native SDK callback]
```

## Follow a single entry point

From the repository root, run `make gphp`. The shop's entry point lives
under `public/` and loads code outside that directory.

| Command | Source used when PHP runs | Ownership |
| --- | --- | --- |
| `bin/gphp run examples/shop/public/index.php Ada` | Host files under the project root | One interpreter until shutdown |
| `bin/gphp build -o hello examples/shop/public/index.php` then `./hello Ada` | A private memory filesystem populated from the embedded ZIP | Writes disappear at exit |
| `bin/gphp http run -readonly examples/shop/public/index.php` | A snapshot of the project at startup | Shared files and a fresh interpreter per request |
| `bin/gphp test -root examples/shop -c -o suite` then `./suite -readonly -run Greeting` | The embedded suite filtered at launch | One filesystem snapshot and separate PHP globals per script |

[Run](../internal/gphp/run.go) handles switches and routes commands.
[resolveProject](../internal/gphp/project.go) converts the shell path
to an absolute root and a slash-separated guest entry. Tests discover
files relative to the selected root. Inline code, stdin and lint bypass
automatic dependency installation. A script's arguments stop flag parsing.
[Spec.Execute](../internal/app/app.go) chooses the mount and dispatches
execution. Script shutdown runs before the final exit status is returned.

## Dependency and build boundaries

[Sync](../internal/mod/mod.go) only installs a locked project with no
vendor tree. [Resolution](../internal/mod/resolve.go) is explicit. It runs
a pinned Composer PHAR with a restricted Packagist binding. The
[locked installer](../internal/mod/install.go) can fetch pinned GitHub ZIPs
without starting the resolver. [Archive caching](../internal/download/cache.go)
validates hits and publishes a download by rename. PHP applications use
their own Composer autoloader and project-relative paths in both modes.

[pack](../internal/gphp/pack.go) walks the project through an OS root,
applies exclusions, rejects nonregular entries and checks the required
scripts. Review the archive inputs before distributing a binary.
[build](../internal/gphp/build.go) generates a temporary main module,
pins the runtime, embeds the ZIP, and invokes Go with workspace discovery
disabled. [Image builds](../internal/gphp/image.go) send a Linux binary,
distribution notices and a scratch Dockerfile to Docker. The target is
selected per binary. Docker can combine both Linux architectures in one tag.

## Interpreter lifetime and isolation

[New](../php.go) opens extensions, filters reserved environment keys and
starts a [reactor](../internal/request.go). Each interpreter has its own
WASI descriptors, memory, callbacks and PHP request. The first instance
starts privately. The second can publish a [static data image](../internal/memory.go)
before PHP initialization. Later instances map private writable pages over
that image and still run PHP startup. This avoids copying static tables on
each creation. No application variables, request randomness, streams or
native handles are restored. The caller must close each interpreter.

The [application snapshot](../internal/image.go) is independent of this
optimization. It freezes files. Repeated writable ZIP mounts use a
[private overlay](../internal/overlay.go) with shared initial bytes.
Each mount owns its directory metadata and copies files on write. A disk Root exposes persistent host writes.
The CLI inherits environment variables and streams. Review the
[host capabilities](library.md#status-and-limits) before running code.

## Native extensions

[Selection](../internal/gphp/builtin.go) separates guest modules from
trusted native inputs. The [builder](../internal/gphp/extension.go) emits
an explicit list of factories in the generated program. A disk run with
extensions reuses a cached runner with per-launch configuration. A packaged
build embeds the application. Native artifacts carry an ABI and target.
The [SDK](../ext/README.md) translates guest offsets for the duration of
a call. Both link and load execute C with host privileges. A shared
library can hold process-global state even across fresh PHP requests.

## Serving and testing

- [Tests](../internal/app/test.go) run PHP scripts in one Go process
  by default. With `-isolate`, each selected file runs in a child process.
  The scheduler retains a window of results in discovery order. A slow
  first script can delay dispatch. A PHP exit status judges each script.
  PHPUnit suites should use their runner to execute assertions.
- [HTTP](../phphttp/handler.go) reads the bounded body, waits for a slot,
  runs PHP and releases the slot before writing a normal buffered response.
  Admission also bounds queued bodies. Streaming retains a slot during writes.
- [FPM](../internal/fpm/pool.go) owns the listener and supervises OS
  processes. A [child](../internal/fpm/worker.go) runs one job at a time.
  Early response completion and availability for another job are separate
  events. Workers own their application mounts. The optional
  [pool image](../internal/poolimage.go) shares one read-only file.

Reproduce the command and transport checks with `make test test-gphp test-fcgi`.
See the [compatibility suite](../compatibility/README.md) for package,
tool and framework coverage.
