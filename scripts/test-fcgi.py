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
    with tempfile.TemporaryDirectory() as host_tmp:
        proc = subprocess.Popen(args, stdin=stdin, env={**os.environ, "TMPDIR": host_tmp})
        try:
            yield proc
        finally:
            if proc.poll() is None:
                proc.terminate()
            proc.wait(timeout=10)


def check(proc, addr):
    previous = ""
    for method, upload in (("POST", False), ("POST", True), ("HEAD", False), ("GET", False)):
        data = b"a=form" if method == "POST" else b""
        if upload:
            data = (b'--testboundary\r\nContent-Disposition: form-data; name="docs[x][]"; filename="a.bin"\r\n'
                    b'Content-Type: application/octet-stream\r\n\r\nx\x00y\r\n--testboundary--\r\n')
        params = dict(
            SERVER_PROTOCOL="HTTP/1.1", REQUEST_METHOD=method, HTTP_HOST="shop.test",
            SERVER_PORT="8443", REMOTE_ADDR="192.0.2.7", HTTPS="on",
            SCRIPT_FILENAME="/wrong.php", DOCUMENT_ROOT="/host", HTTP_COOKIE="b=ok",
            REQUEST_URI="/route?q=query", QUERY_STRING="q=query",
            CONTENT_TYPE="application/x-www-form-urlencoded", CONTENT_LENGTH=str(len(data)),
        )
        if previous:
            params["HTTP_X_PREVIOUS_UPLOAD"] = previous
        if upload:
            params["CONTENT_TYPE"] = "multipart/form-data; boundary=testboundary"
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
        if upload:
            previous = next(line.split(b": ", 1)[1].decode() for line in headers.splitlines()
                            if line.lower().startswith(b"x-upload: "))
            assert previous.startswith("/tmp/"), previous
            expected = b"a.bin|0|3|x\x00y"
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
if (file_exists('/tmp/saved')) exit(1);
if (isset($_SERVER['HTTP_X_PREVIOUS_UPLOAD']) && file_exists($_SERVER['HTTP_X_PREVIOUS_UPLOAD'])) exit(1);
if (!empty($_FILES)) {
    $doc = $_FILES['docs'];
    header('X-Upload: '.$doc['tmp_name']['x'][0]);
    if (is_uploaded_file(__FILE__) || move_uploaded_file(__FILE__, '/invalid')) exit(1);
    $src = $doc['tmp_name']['x'][0];
    if (!is_uploaded_file($src) || !move_uploaded_file($src, '/tmp/saved') ||
        is_uploaded_file($src) || move_uploaded_file($src, '/tmp/again')) exit(1);
    echo $doc['name']['x'][0], '|', $doc['error']['x'][0], '|', $doc['size']['x'][0], '|',
         file_get_contents('/tmp/saved');
    return;
}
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
