<?php
$id = uuid_create();
if (!uuid_is_valid($id) || uuid_compare($id, uuid_unparse(uuid_parse($id))) !== 0) {
    throw new RuntimeException('UUID round trip failed');
}
$message = str_repeat("東京\0\xff", 2048);
if (lzf_decompress(lzf_compress($message)) !== $message) {
    throw new RuntimeException('LZF round trip failed');
}
echo "UUID and LZF passed\n";
