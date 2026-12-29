"""Measure FastCGI batch latency and aggregate RSS. Requires cgi-fcgi and ps."""
import concurrent.futures
import os
import re
import sys
import shutil
from pathlib import Path
import statistics
import subprocess
import tempfile
import time

def private_mib(pid):
    if sys.platform == "darwin":
        # Estimate private resident pages from vmmap region accounting.
        data = subprocess.check_output(["vmmap", "-resident", "-wide", str(pid)], text=True)
        regions = re.findall(r"\[\s*\S+\s+(\S+)\s+(\S+)\s+\S+\] \S+ SM=(PRV|COW)", data)
        if not regions:
            raise RuntimeError("missing vmmap regions")
        values = (resident if mode == "PRV" else dirty for resident, dirty, mode in regions)
        return sum(float(v[:-1]) * 1024**("BKMG".index(v[-1])-2) if not v.isdigit() else int(v) / 2**20 for v in values)
    data = Path(f"/proc/{pid}/smaps_rollup").read_text()
    return sum(int(kb) for kb in re.findall(r"Private_(?:Clean|Dirty):\s+(\d+) kB", data)) / 1024


with tempfile.TemporaryDirectory() as directory:
    root = Path(directory)
    entry = root / 'index.php'
    entry.write_text('<?php usleep(10000); echo "ok";')
    sock = str(root / 'app.sock')
    def request(_):
        result = subprocess.check_output([shutil.which('cgi-fcgi'), '-bind', '-connect', sock],
            env={'REQUEST_METHOD':'GET','SERVER_PROTOCOL':'HTTP/1.1','REQUEST_URI':'/'},timeout=20)
        assert result.endswith(b'ok'), result

    for n in (1,4,8):
        started = time.perf_counter()
        master = subprocess.Popen([os.getenv('GPHP','bin/gphp'),'fpm',*sys.argv[1:],'-pm','static','-max-children',str(n),'-addr','unix:'+sock,str(entry)])
        try:
            for _ in range(200):
                children = subprocess.run(['pgrep','-P',str(master.pid)],capture_output=True,text=True).stdout.split()
                if len(children)==n:
                    break
                time.sleep(.05)
            assert len(children)==n
            samples=[]
            with concurrent.futures.ThreadPoolExecutor(n) as pool:
                for i in range(32):
                    start=time.perf_counter()
                    list(pool.map(request,range(n)))
                    samples.append(round((time.perf_counter()-start)*1000,2))
                    if i == 0:
                        startup = round((time.perf_counter()-started)*1000, 2)
            if os.getenv("GPHP_BENCH_PRIVATE"):
                parent = private_mib(master.pid)
                total = parent + sum(private_mib(pid) for pid in children)
                print(n, "workers, master launch through first batch ms, warm master private MiB, warm total private MiB",
                      startup, round(parent, 1), round(total, 1), flush=True)
            rss = subprocess.check_output(['ps','-o','rss=','-p',','.join(children+[str(master.pid)])])
            print(n, 'workers, batch ms, first, second, warm median, warm p95, summed RSS MiB',
                  *samples[:2],statistics.median(samples[2:]),sorted(samples[2:])[-2],round(sum(map(int,rss.split()))/1024,1),flush=True)
        finally:
            master.terminate()
            master.wait(timeout=35)
            Path(sock).unlink(missing_ok=True)
