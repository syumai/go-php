"""Validate the same WordPress operations on the PHP CLI and gphp."""
import json
from pathlib import Path
import statistics
import subprocess
import sys
import time

work = Path('.work')
root = work / 'wordpress'
direct = (work / 'direct.php').read_text().replace("__DIR__.'/wordpress/'", "__DIR__.'/'")
(root / 'article.php').write_text(direct)
head = direct.split('$post =')[0].replace('<?php', '<?php $start=hrtime(true);')
script = root / 'bench.php'
script.write_text(head + '$boot=hrtime(true)-$start;\n' + Path('features.php').read_text()[5:])
commands = {'native': [sys.argv[1], '-n'], 'gphp': ['../bin/gphp', 'run']}
samples = {name: [] for name in commands}
expected = None
for i in range(11):
    for name in list(commands)[::1 if i % 2 else -1]:
        start = time.monotonic_ns()
        p = subprocess.run(commands[name] + [script], capture_output=True, check=True)
        wall = time.monotonic_ns() - start
        row = json.loads(p.stdout)
        signature = {k: (n, digest) for k, (n, _, digest) in row['features'].items()}
        if expected is None:
            expected = signature
        if (p.stderr or row['version'] != '8.6.1' or row['wp'] != '6.9.1'
                or signature != expected or len(signature) != 7):
            raise ValueError((name, row, p.stderr))
        if i:
            samples[name].append(dict(wall=wall, boot=row['boot'], peak=row['peak'],
                                      **{k: ns/n for k, (n, ns, _) in row['features'].items()}))
(work / 'features.json').write_text(json.dumps(dict(checks=expected, results=samples), indent=2)+'\n')
for key in samples['native'][0]:
    print(key, *(round(statistics.median(r[key] for r in rows), 1) for rows in samples.values()))
