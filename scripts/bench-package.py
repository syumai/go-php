"""Measure packaging from empty and populated Go build caches on Linux or macOS."""
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import time


def archive_size(executable):
    data = executable.read_bytes()
    comment = b"gphp-app-v1"
    end = data.rindex(comment)
    while data[end-22:end-18] != b"PK\x05\x06":
        end = data.rindex(comment, 0, end)
    directory_size, offset = struct.unpack_from("<II", data, end - 10)
    return offset + directory_size + 22 + len(comment)


with tempfile.TemporaryDirectory() as tmp:
    target = Path(tmp, "shop")
    env = dict(os.environ, GOCACHE=str(Path(tmp, "cache")), GPHP_MODULE_DIR=str(Path.cwd()))
    for state in ("cold", "warm"):
        start = time.perf_counter()
        with subprocess.Popen([env.get("GPHP","bin/gphp"),"build","-o",target,
                               "examples/shop/public/index.php"],env=env) as child:
            _, status, usage = os.wait4(child.pid,0)
            child.returncode = os.waitstatus_to_exitcode(status)
            if child.returncode:
                sys.exit(child.returncode)
        elapsed = time.perf_counter() - start
        if subprocess.check_output([target,"CI"]).strip() != b"Hello, CI!":
            raise RuntimeError("invalid shop output")
        print(json.dumps(dict(cache=state, seconds=round(elapsed,3),
            max_rss_bytes=usage.ru_maxrss*(1 if sys.platform=="darwin" else 1024),
            archive_bytes=archive_size(target), executable_bytes=target.stat().st_size)),flush=True)
