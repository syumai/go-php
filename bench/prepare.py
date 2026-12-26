"""Generate identical, self-contained PHP documents in .work/."""
import base64
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tarfile

work = Path('.work')
work.mkdir(exist_ok=True)


def fetch(name, url, digest):
    path = work / name
    if not path.exists():
        subprocess.run(['curl', '-fsSL', '--retry', '3', url, '-o', path], check=True)
    if hashlib.sha256(path.read_bytes()).hexdigest() != digest:
        raise ValueError(f'Checksum mismatch for {name}')
    return path


def sources(path, prefix):
    with tarfile.open(path) as archive:
        return {m.name[len(prefix):]: archive.extractfile(m).read()
                for m in archive if m.isfile() and m.name.startswith(prefix)
                and m.name.endswith('.php')}


def save(name, source):
    (work / (name + '.php')).write_text(source)


def wordpress_archive():
    return fetch('wordpress.tar.gz', 'https://wordpress.org/wordpress-6.9.1.tar.gz',
               '85c8436998870e42a39ae7558b096d19d294a0cd2adb7c87ee764db973b01953')


def generate(php):
    save('Echo', '<?= 42 ?>')
    save('Loop', '<?php $s=0;for($i=0;$i<200000;$i++)$s+=$i;echo $s;')
    save('Fib', '<?php function f($n){return $n<2?$n:f($n-1)+f($n-2);}echo f(28);')
    parsedown = fetch('Parsedown.php',
                      'https://raw.githubusercontent.com/erusev/parsedown/1.8.0/Parsedown.php',
                      '34075a6f176841dbb91ca6a26ac7455b5bb576e368cfadb8249edb79d67b1a06')
    save('Markdown', parsedown.read_text() + r"""
$md = str_repeat("## Section\n\nA **bold** [link](https://example.org/).\n\n- one\n- two\n\n", 100);
$html = (new Parsedown())->text($md);
if (substr_count($html, '<h2>') !== 100) throw new RuntimeException('Markdown failed');
echo hash('sha256', $html);
""")
    semver = fetch('semver.tar.gz',
                   'https://codeload.github.com/composer/semver/tar.gz/refs/tags/3.4.4',
                   '5b170e2c3cfffb699e4dfd3836852d6a084d82c9d211aebe79707c1de831feca')
    classes = sources(semver, 'semver-3.4.4/src/')
    encoded = {k: base64.b64encode(v).decode() for k, v in classes.items()}
    save('Semver', "<?php\n$src=json_decode('" + json.dumps(encoded) + """',true);
spl_autoload_register(function($name) use ($src) {
    $file = str_replace(chr(92), '/', substr($name, 16)).'.php';
    eval('?>'.base64_decode($src[$file]));
});
$versions = [];
for ($i=0; $i<200; $i++) $versions[] = ($i%4).'.'.($i%10).'.'.$i;
echo count(Composer\\Semver\\Semver::satisfiedBy($versions, '^1.0 || ^2.0'));
""")
    wp = wordpress_archive()
    files = sources(wp, 'wordpress/')
    template = Path('wordpress.php').read_text()

    def bundle(paths):
        items = ["'%s'=>'%s'" % (k, base64.b64encode(files[k]).decode())
                 for k in sorted(paths) if k in files]
        return template.replace('/*FILES*/', ','.join(items))

    # Trace the core files once to fit within the 16 MiB document limit.
    full = bundle(k for k in files if k.startswith(('wp-includes/', 'wp-admin/'))
                  or k == 'wp-settings.php')
    trace = full + "echo 'FILES:', json_encode(array_keys(BenchStream::$used));"
    result = subprocess.check_output([php, '-n'], input=trace, text=True)
    save('WordPress', bundle(json.loads(result.split('FILES:')[1])))


if __name__ == '__main__':
    if len(sys.argv) == 1:
        fetch('php-8.6.1.tar.xz', 'https://www.php.net/distributions/php-8.6.1.tar.xz',
              '0f10e14e6ba8727db99623ec63f71db63f7057bb64553b6da5b6332673cb95dd')
    else:
        if sys.argv[1] == '--wordpress':
            wordpress_archive()
        else:
            generate(sys.argv[1])
