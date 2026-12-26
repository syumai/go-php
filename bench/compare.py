"""Interleave the three runtimes. Reject any differing or missing output."""
from pathlib import Path
from statistics import median
import subprocess
import sys
import time

# Batch size for in-process samples, followed by the exact output of one run.
cases = {
    'Echo': (20, '42'),
    'Loop': (10, '19999900000'),
    'Fib': (2, '317811'),
    'Markdown': (6, '90aaedeae390130d633b1079e0753f907e589221d17e44448c677a643e9fc177'),
    'Semver': (6, '100'),
    'WordPress': (1, '6.9.1:411ee74335e73cd745d10c63fc0510c6c5f07c5a55a98ca14759ee4779e15446'),
}
node = ['node', '--no-warnings', 'worker.mjs', '../../php-wasm/php-wasi.wasm']
commands = {
    'CLI': {'native': [sys.argv[1], '-n'], 'go': ['../bin/gphp', 'run', '-'], 'wasi': node},
    'Embedded': {'native': ['.work/native'], 'go': ['.work/go'], 'wasi': node},
}
samples = {host: [] for host in commands['CLI']}
for name, (batch, output) in cases.items():
    source = Path(f'.work/{name}.php').read_bytes()
    for mode, workers in commands.items():
        n = batch if mode == 'Embedded' else 0
        times = {host: [] for host in workers}
        for i in range(10):
            order = list(workers)
            k = i % len(order)
            for host in order[k:] + order[:k]:
                cmd = workers[host] + ([str(n)] if n else [])
                start = time.monotonic_ns()
                p = subprocess.run(cmd, input=source, capture_output=True, timeout=60)
                elapsed = time.monotonic_ns() - start
                if p.returncode or p.stdout != output.encode() * (n + 1) or (not n and p.stderr):
                    raise RuntimeError((host, mode, name, p.returncode, p.stdout[:120], p.stderr[:300]))
                ns = int(p.stderr) / n if n else elapsed
                times[host].append(ns)
                samples[host].append(f'Benchmark{mode}/{name} {n or 1} {ns:.0f} ns/op')
        print(mode, name, *(f'{host}={median(t)/1e6:.3f}ms' for host, t in times.items()), flush=True)

for host, lines in samples.items():
    Path(f'.work/{host}.txt').write_text('\n'.join(lines) + '\n')
