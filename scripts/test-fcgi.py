"""Exercise the source and packaged FastCGI responders with libfcgi."""
import contextlib
import os
from pathlib import Path
import shutil
import socket
import subprocess
import tempfile
import time

gphp = Path(os.environ.get("GPHP", "bin/gphp")).resolve()
client = shutil.which("cgi-fcgi")
if not client:
    raise SystemExit("Install libfcgi-bin on Debian or fcgi on macOS")


@contextlib.contextmanager
def server(*args, stdin=None):
    proc = subprocess.Popen(args, stdin=stdin)
    try:
        yield proc
    finally:
        if proc.poll() is None:
            proc.terminate()
        proc.wait(timeout=10)


def check(proc, addr):
    for method in ("POST", "HEAD", "GET"):
        data = b"a=form" if method == "POST" else b""
        params = dict(
            SERVER_PROTOCOL="HTTP/1.1", REQUEST_METHOD=method, HTTP_HOST="shop.test",
            SERVER_PORT="8443", REMOTE_ADDR="192.0.2.7", HTTPS="on",
            SCRIPT_FILENAME="/wrong.php", DOCUMENT_ROOT="/host", HTTP_COOKIE="b=ok",
            REQUEST_URI="/route?q=query", QUERY_STRING="q=query",
            CONTENT_TYPE="application/x-www-form-urlencoded", CONTENT_LENGTH=str(len(data)),
        )
        for _ in range(100):
            assert proc.poll() is None, "server exited"
            reply = subprocess.run([client, "-bind", "-connect", addr], env=params,
                                   input=data, capture_output=True, timeout=15)
            if reply.returncode == 0:
                break
            time.sleep(0.05)
        reply.check_returncode()
        headers, body = reply.stdout.split(b"\r\n\r\n", 1)
        assert b"Status: 201" in headers and b"X-Test: yes" in headers, reply.stdout
        expected = b"query|form|ok" if data else b"query||ok"
        assert body == (b"" if method == "HEAD" else expected), reply.stdout


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    app = root / "app"
    app.mkdir()
    entry = app / "index.php"
    entry.write_text("""<?php
if ($_SERVER['SCRIPT_FILENAME'] !== '/index.php' || $_SERVER['DOCUMENT_ROOT'] !== '/' ||
    $_SERVER['SERVER_PORT'] !== '8443' || $_SERVER['HTTP_HOST'] !== 'shop.test' ||
    $_SERVER['REMOTE_ADDR'] !== '192.0.2.7' || $_SERVER['HTTPS'] !== 'on' ||
    $_SERVER['REQUEST_URI'] !== '/route?q=query') exit(1);
http_response_code(201);
header('X-Test: yes');
echo $_GET['q'], '|', $_POST['a'] ?? '', '|', $_COOKIE['b'];
""")
    sock = root / "app.sock"
    with server(gphp, "fcgi", "run", "-readonly", "-addr", "unix:"+str(sock), entry) as proc:
        check(proc, str(sock))
    assert not sock.exists()
    exe = root / "worker"
    subprocess.run([gphp, "fcgi", "build", "-o", exe, entry], check=True)
    shutil.rmtree(app)
    with socket.socket() as listener:
        listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        listener.bind(("127.0.0.1", 0))
        listener.listen()
        addr = "127.0.0.1:%d" % listener.getsockname()[1]
        with server(exe, "-addr", "stdin", stdin=listener) as proc:
            check(proc, addr)
    with server(exe, "-addr", addr) as proc:
        check(proc, addr)
print("FastCGI checks passed")
