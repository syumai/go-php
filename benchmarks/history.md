# Earlier CLI build comparison

Apple M2 Pro (12 cores, 16 GiB), macOS arm64, Go 1.27.5, CGO_ENABLED=0.
We alternated three runs each of [8ef0e87](https://github.com/syumai/go-php/tree/8ef0e8708cebca6f9663c80a50e36cd02ff19fe5)
and the code generated from php-wasm 4203ed9.

| Metric | Before | After |
| --- | ---: | ---: |
| Cold build, median | 18.882 s | 5.930 s |
| Unchanged rebuild, median | 0.101 s | 0.071 s |
| Default binary | 28,395,762 B | 24,839,874 B |
| Both built with -ldflags="-s -w" | 18,808,578 B | 16,401,634 B |

Each trial built the former document CLI with `-buildvcs=false` and a fresh GOCACHE.
This includes the standard library and excludes PHP compilation and code generation.
Use `python3 scripts/bench-build.py ../go-php-before .` to compare two checkouts containing gphp.

Median CLI startup through exit for `<?= 42 ?>` on stdin increased from 5.48 ms
to 15.32 ms across 30 runs per stripped binary. The Go API pays the initial
decompression cost only once per process.
