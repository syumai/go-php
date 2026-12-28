<?php
// Composer preserves //server paths for Windows shares. The WASI project
// root is always /, so joining it with /app must yield /app for PSR-4.
namespace Composer\Util {
    function strpos(string $haystack, string $needle, int $offset = 0): int|false {
        if ($needle === '//' && $offset === 0 && str_starts_with($haystack, '//')) {
            return false;
        }
        return \strpos($haystack, $needle, $offset);
    }
}

// Symfony's executable probe otherwise tries to spawn a shell under WASI.
namespace Symfony\Component\Process {
    function exec($command) { return false; }
}

namespace {
    // Composer's ZipDownloader uses this subset of ZipArchive. PharData reads
    // ZIPs, but its extractTo requires chmod, which WASI does not support.
    final class ZipArchive {
        private PharData $archive;
        private array $files;
        private string $prefix;

        public function open(string $file): bool {
            $this->archive = new PharData($file);
            $this->prefix = 'phar://' . realpath($file) . '/';
            $this->files = iterator_to_array(new RecursiveIteratorIterator($this->archive), false);
            return true;
        }

        public function count(): int { return count($this->files); }

        public function statIndex(int $i): array {
            $f = $this->files[$i];
            return ['size' => $f->getSize(), 'comp_size' => $f->getCompressedSize()];
        }

        public function extractTo(string $path): bool {
            foreach ($this->files as $file) {
                $src = $file->getPathname();
                if (!str_starts_with($src, $this->prefix)) {
                    throw new RuntimeException("Unexpected archive entry: $src");
                }
                $dest = $path . '/' . substr($src, strlen($this->prefix));
                if (!is_dir(dirname($dest))) {
                    mkdir(dirname($dest), 0777, true);
                }
                if (!copy($src, $dest)) {
                    throw new RuntimeException("Failed to extract $src");
                }
            }
            return true;
        }

        public function close(): void { unset($this->files, $this->archive); }
    }

    // Composer treats the WASI root as a different top-level volume and
    // emits absolute application paths in its static map. Keep it relocatable
    // when the same vendor tree is used by native PHP or another mount.
    register_shutdown_function(static function () {
        $manifest = json_decode(file_get_contents('/composer.json'), true);
        $dir = trim($manifest['config']['vendor-dir'] ?? 'vendor', '/');
        $file = "/$dir/composer/autoload_static.php";
        if (!is_file($file)) {
            return;
        }
        $relative = "__DIR__ . '" . str_repeat('/..', substr_count($dir, '/') + 2) . "'";
        $source = file_get_contents($file);
        $fixed = str_replace(" => '/' . '/", " => $relative . '/", $source);
        if ($source !== $fixed && file_put_contents($file, $fixed) === false) {
            throw new RuntimeException("Cannot make $file relocatable");
        }
    });

    require __DIR__ . '/composer.phar';
}
