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

    require __DIR__ . '/composer.phar';
}
