<?php
namespace Symfony\Component\Process {
    function exec($command) { return false; }
}

namespace Composer\Util {
    function file_get_contents($filename, ...$args) {
        if (!str_starts_with($filename, 'https://')) {
            return \file_get_contents($filename, ...$args);
        }
        [$status, $data] = \gphp_packagist($filename);
        $GLOBALS['gphp_headers'] = ["HTTP/1.1 ".$status, 'Content-Type: application/json'];
        return $data;
    }
    function http_clear_last_response_headers() { unset($GLOBALS['gphp_headers']); }
    function http_get_last_response_headers() { return $GLOBALS['gphp_headers'] ?? null; }
}

namespace {
    require __DIR__.'/composer.phar';
}
