"""Measure end-to-end startup of stripped binaries built with make build."""
from pathlib import Path
from statistics import median
import subprocess
import sys
import time

samples = {Path(repo).resolve() / 'bin/gphp': [] for repo in sys.argv[1:] or ['.']}
for i in range(30):
    for cli in list(samples)[::(-1 if i % 2 else 1)]:
        start = time.perf_counter_ns()
        output = subprocess.check_output([cli, 'run', '-'], input=b'<?= 42 ?>')
        elapsed = (time.perf_counter_ns() - start) / 1e6
        if output != b'42':
            raise RuntimeError(f'Unexpected CLI output: {output!r}')
        samples[cli].append(elapsed)
for cli, times in samples.items():
    print(cli, 'bytes', cli.stat().st_size, 'median_ms', round(median(times), 3))
