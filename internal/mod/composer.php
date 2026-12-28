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

namespace {
    require __DIR__.'/process.php';
}

namespace {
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
