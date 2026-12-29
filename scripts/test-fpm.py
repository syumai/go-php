"""Verify process lifetimes and response completion with actual FastCGI clients."""
import os
import shutil
import signal
import subprocess
import tempfile
import time
from pathlib import Path

gphp = Path(os.environ.get("GPHP", "bin/gphp")).resolve()
client = shutil.which("cgi-fcgi")


def until(condition):
    for _ in range(200):
        if condition():
            return
        time.sleep(0.05)
    raise AssertionError("timed out waiting for pool state")


def children():
    assert master.poll() is None
    result = subprocess.run(["pgrep", "-P", str(master.pid)], capture_output=True)
    return set(map(int, result.stdout.split()))


def request(path):
    return subprocess.Popen([client, "-bind", "-connect", str(sock)],
                            env={"REQUEST_METHOD": "GET", "REQUEST_URI": path,
                                 "SERVER_PROTOCOL": "HTTP/1.1", "HTTP_HOST": "test.local"},
                            stdout=subprocess.PIPE)


def response(proc):
    data, _ = proc.communicate(timeout=12)
    assert proc.returncode == 0
    return data.split(b"\r\n\r\n", 1)


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    entry = root / "index.php"
    entry.write_text("""<?php
if ($_SERVER['REQUEST_URI'] !== '/finish') {
    echo file_exists(__DIR__.'/done') ? 'done' : 'waiting';
    return;
}
header('X-Phase: before');
http_response_code(202);
echo "early";
ob_flush();
ob_start();
echo "\\0reply";
if (!fastcgi_finish_request() || fastcgi_finish_request()) exit(1);
header('X-Phase: after');
echo "too late";
file_put_contents(__DIR__.'/busy', '1');
while (!file_exists(__DIR__.'/release')) { clearstatcache(); usleep(10000); }
file_put_contents(__DIR__.'/done', '1');
""")
    for mode in ("static", "dynamic", "ondemand"):
        sock = root / (mode + ".sock")
        for marker in ("release", "done", "busy"):
            (root / marker).unlink(missing_ok=True)
        master = subprocess.Popen([gphp, "fpm", "run", "-addr", "unix:" + str(sock),
                                   "-pool-image", "-pm", mode, "-max-children", "2" if mode == "dynamic" else "1",
                                   "-max-requests", "2", "-process-idle-timeout", "1s", entry])
        try:
            until(sock.exists)
            until(lambda: len(children()) == int(mode != "ondemand"))
            headers, body = response(request("/finish"))
            assert b"Status: 202" in headers and b"X-Phase: before" in headers, headers
            assert body == b"early\0reply", body
            until((root / "busy").exists)
            until(lambda: len(children()) == (2 if mode == "dynamic" else 1))
            original = children()
            second = request("/")
            if mode == "dynamic":
                assert response(second)[1] == b"waiting"
            else:
                time.sleep(0.2)
                assert second.poll() is None
            (root / "release").touch()
            until((root / "done").exists)
            if mode != "dynamic":
                assert response(second)[1] == b"done"
                until(lambda: not children().intersection(original))
            if mode == "ondemand":
                assert response(request("/"))[1] == b"done"
                until(lambda: not children())
            if mode == "static":
                until(lambda: len(children()) == 1)
                pid = next(iter(children()))
                os.kill(pid, signal.SIGKILL)
                until(lambda: len(children()) == 1 and pid not in children())
                assert response(request("/"))[1] == b"done"
            if mode == "dynamic":
                master.send_signal(signal.SIGUSR2)
                until(lambda: len(children()) == 1 and not children().intersection(original))
            print(mode, "passed")
        finally:
            (root / "release").touch()
            master.terminate()
            master.wait(timeout=10)

    sock = root / "pool.sock"
    pool = root / "pool.conf"
    pool.write_text(f"""[shop]
listen = {sock}
pm = static
pm.max_children = 1
request_terminate_timeout = 2s
""")
    entry.write_text("""<?php
if ($_SERVER['REQUEST_URI'] === '/hang') {
    while (true) { usleep(10000); }
}
echo 'ready';
fastcgi_finish_request();
echo 'hidden';
""")
    exe = root / "worker"
    subprocess.run([gphp, "fpm", "build", "-pool-image", "-y", pool, "-o", exe, entry], check=True)
    pool.unlink()
    entry.unlink()
    master = subprocess.Popen([exe])
    try:
        until(sock.exists)
        assert response(request("/"))[1] == b"ready"
        original = children()
        assert b"Status: 502" in response(request("/hang"))[0]
        until(lambda: len(children()) == 1 and not children().intersection(original))
        assert response(request("/"))[1] == b"ready"
        print("pool config and hard timeout passed")
    finally:
        master.terminate()
        master.wait(timeout=10)
