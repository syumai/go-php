"""Collect the SKIPIF, FILE and EXPECT sections of scalar upstream PHPT cases."""
import hashlib
import io
from pathlib import Path
import sys
import tarfile
from urllib.request import urlopen

out = Path(sys.argv[1])
for name, cases in {
    "base58": ["base58_encode", "base58_decode"],
    "lzf": ["002", "003", "006"],
    "uuid": ["uuid_create", "uuid_is_valid", "uuid_parse", "uuid_unparse", "uuid_compare"],
}.items():
    # Use the exact PECL release just compiled by gphp.
    lines = (Path(name) / "THIRD_PARTY_NOTICES").read_bytes().splitlines()
    with urlopen(lines[1].decode(), timeout=60) as response:
        data = response.read()
    if hashlib.sha256(data).hexdigest() != lines[2].decode().removeprefix("SHA256 "):
        sys.exit(f"{name} checksum mismatch")
    with tarfile.open(fileobj=io.BytesIO(data)) as archive:
        for case in cases:
            filename, = (p for p in archive.getnames() if p.endswith(f"/tests/{case}.phpt"))
            test = archive.extractfile(filename).read().replace(b"\r\n", b"\n")
            if name == "base58":
                Path("base-tests").mkdir(exist_ok=True)
                (Path("base-tests") / f"{case}.phpt").write_bytes(test)
                continue
            body, expected = test.split(b"--FILE--\n")[1].split(b"--EXPECT--\n")
            skip = test.split(b"--SKIPIF--\n")[1].split(b"\n--")[0]
            (out / f"{case}.skip.php").write_bytes(skip)
            (out / f"{case}.php").write_bytes(body)
            (out / f"{case}.expect").write_bytes(expected.strip())
