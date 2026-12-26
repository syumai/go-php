"""Native-only WordPress control using files on disk and the same database stub."""
from pathlib import Path
from statistics import median
import subprocess
import sys
import tarfile
import time

work = Path('.work')
template = Path('wordpress.php').read_text()
# Extract just the core from the verified upstream archive.
root = work / 'wordpress'
with tarfile.open(work / 'wordpress.tar.gz') as archive:
    for member in archive:
        if member.isfile() and member.name.startswith(
                ('wordpress/wp-settings.php', 'wordpress/wp-admin/', 'wordpress/wp-includes/')):
            target = work / member.name
            if '..' in target.parts:
                raise ValueError(member.name)
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(archive.extractfile(member).read())

content = root / 'wp-content'
content.mkdir(exist_ok=True)
db = template.split("<<<'DB'\n")[1].split('\nDB);')[0]
(content / 'db.php').write_text(db)
header = template.split('class BenchStream')[0]
script = header.replace("'wpbench://core/'", "__DIR__.'/wordpress/'")
script += "require ABSPATH." + template.split('require ABSPATH.')[1]
path = work / 'direct.php'
path.write_text(script)
times = []
for i in range(11):
    start = time.monotonic_ns()
    result = subprocess.run([sys.argv[1], '-n', path], capture_output=True, check=True)
    elapsed = time.monotonic_ns() - start
    if result.stderr or result.stdout != b'6.9.1:411ee74335e73cd745d10c63fc0510c6c5f07c5a55a98ca14759ee4779e15446':
        raise RuntimeError((result.stdout[:300], result.stderr[:300]))
    if i:
        times.append(elapsed)
(work / 'direct.txt').write_text(''.join(f'BenchmarkCLI/WordPressFiles 1 {t} ns/op\n' for t in times))
print('Native CLI WordPress from disk', round(median(times)/1e6, 3), 'ms')
