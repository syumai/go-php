"""Measure the CLI with fresh caches without altering the user's Go cache."""
import argparse
import os
from pathlib import Path
from statistics import median
import subprocess
import tempfile
import time

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--runs", type=int, default=3)
parser.add_argument("repos", nargs="*", default=["."])
args = parser.parse_args()
if args.runs < 1:
    parser.error("--runs must be positive")

def measure(repo):
    with tempfile.TemporaryDirectory() as work:
        env = dict(os.environ, CGO_ENABLED="0", GOCACHE=str(Path(work, "cache")))
        target = Path(work, "gphp")

        def build(*flags):
            start = time.perf_counter()
            subprocess.run(["go", "build", "-buildvcs=false", *flags, "-o",
                            target, "./cmd/gphp"], cwd=repo, env=env, check=True)
            elapsed = time.perf_counter() - start
            out = subprocess.check_output([target, "run", "-"], input=b"<?= 6 * 7 ?>")
            if out != b"42":
                raise RuntimeError(f"CLI smoke test failed: {out!r}")
            return elapsed, target.stat().st_size

        cold, size = build()
        warm, _ = build()
        _, stripped = build("-ldflags=-s -w")
        return cold, warm, size, stripped

print(subprocess.check_output(["go", "version"], text=True).strip(), "CGO_ENABLED=0")
print("repo  run  cold_s  warm_s  bytes  stripped_bytes")
samples = {repo: [] for repo in args.repos}
for i in range(args.runs):
    for repo in args.repos[::(-1 if i % 2 else 1)]:
        row = measure(repo)
        samples[repo].append(row)
        print(repo, i+1, *[round(v, 3) for v in row], flush=True)
for repo, rows in samples.items():
    print(repo, "median", *[round(median(v), 3) for v in zip(*rows)])
