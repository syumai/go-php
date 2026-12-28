<?php
require __DIR__.'/index.php';
$data = str_repeat("東京\x00\xff", 4096);
if (gzuncompress(demo_compress($data, 6)) !== $data ||
    gzuncompress(demo_compress('')) !== '' || demo_compress('bad', 10) !== false) {
    throw new RuntimeException('zlib round trip failed');
}
echo "zlib ok\n";
