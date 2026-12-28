<?php
function check($ok, string $name): void {
    if (!$ok) throw new RuntimeException($name);
}

check(defined('GPHP_PUREGO') && GPHP_PUREGO, 'profile');
$loaded = array_map('strtolower', get_loaded_extensions());
sort($loaded);
check($loaded === ['core','date','hash','json','lexbor','pcre','random','reflection','spl','standard','uri'], 'unexpected extension');
check(!class_exists('PDO') && !class_exists('SQLite3') && !class_exists('DOMDocument'), 'class fallback');
check(!function_exists('openssl_pkey_new') && !function_exists('imageftbbox'), 'function fallback');
check((new ReflectionFunction('openssl_encrypt'))->isUserDefined(), 'C extension still registered');
check(mb_strlen('A東京') === 3 && mb_substr('A東京', -2, 1) === '東', 'UTF-8');
check(mb_strpos('A東京', '京') === 2 && mb_strtoupper('é') === 'É', 'case');
check(!mb_check_encoding("\xff") && ctype_alnum('abc123') && !ctype_digit('1a'), 'ctype');
check(iconv('UTF-16LE','UTF-8',iconv('UTF-8','UTF-16LE','東京')) === '東京', 'iconv');
check(bcmul('0.10','3.4',2) === '0.34' && bcdiv('-1','3',2) === '-0.33', 'decimal');
check(gmp_strval(gmp_add(gmp_init('18446744073709551616'),42)) === '18446744073709551658', 'integer');
check(gmp_strval(gmp_import(gmp_export(gmp_pow(2,80)))) === '1208925819614629174706176', 'binary integer');

$data = "demo\0\xff";
check(gzdecode(gzencode($data)) === $data && gzdecode(gzencode($data), 3) === false, 'gzip');
check(gzuncompress(gzcompress($data)) === $data && gzinflate(gzdeflate($data)) === $data, 'deflate');
check(openssl_digest($data, 'sha256') === hash('sha256', $data), 'digest');
$key = openssl_random_pseudo_bytes(32, $strong);
$iv = random_bytes(12);
$ciphertext = openssl_encrypt($data, 'aes-256-gcm', $key, 0, $iv, $tag, 'aad');
check($strong && is_string($ciphertext) && strlen($tag) === 16, 'AES-GCM');
check(openssl_decrypt($ciphertext,'aes-256-gcm',$key,0,$iv,$tag,'aad') === $data, 'decrypt');
check(openssl_decrypt($ciphertext,'aes-256-gcm',$key,0,$iv,$tag,'other') === false, 'reject bad AAD');
check(openssl_encrypt($data, 'aes-256-cbc', $key) === false, 'unsupported cipher');
check((new finfo(FILEINFO_MIME_TYPE))->buffer('%PDF-1.7') === 'application/pdf', 'MIME');
$im = imagecreatetruecolor(3, 2);
$color = imagecolorallocate($im, 22, 33, 44);
check(imagesetpixel($im, 1, 0, $color), 'pixel');
ob_start();
check(imagepng($im), 'encode PNG');
$png = ob_get_clean();
$copy = imagecreatefromstring($png);
check(imagesx($copy) === 3 && imagesy($copy) === 2 && imagecolorat($copy,1,0) === $color, 'decode PNG');
ob_start();
check(imagejpeg($im), 'encode JPEG');
check(imagesx(imagecreatefromstring(ob_get_clean())) === 3, 'decode JPEG');
$zip = new ZipArchive;
$file = sys_get_temp_dir() . '/purego-' . bin2hex(random_bytes(8)) . '.zip';
check($zip->open($file, ZipArchive::CREATE) === true, 'open');
check(!$zip->addFromString('../bad', 'bad') && $zip->addFromString('files/data', $data), 'add');
check($zip->close() && $zip->open($file, ZipArchive::RDONLY) === true, 'reopen');
check($zip->getFromName('files/data') === $data && $zip->close(), 'read ZIP');
unlink($file);
echo "purego ok\n";
