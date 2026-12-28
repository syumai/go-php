// Evaluated once per interpreter before the application's first statement.
const GPHP_PUREGO = true;
function __gphp_bytes($op, $data, ...$args) {
    $result = __gphp_ext($op, [base64_encode($data), ...$args]);
    return $result === false ? false : base64_decode($result, true);
}
function __gphp_utf8($encoding) {
    if ($encoding !== null && !in_array(strtoupper($encoding), ['UTF8', 'UTF-8'], true)) {
        throw new ValueError('Only UTF-8 is available in this build');
    }
}
function mb_internal_encoding(?string $encoding = null) {
    __gphp_utf8($encoding);
    return $encoding === null ? 'UTF-8' : true;
}
function mb_check_encoding($value, ?string $encoding = null): bool {
    __gphp_utf8($encoding);
    if (is_array($value)) {
        foreach ($value as $key => $part) {
            if (!mb_check_encoding($key) || !mb_check_encoding($part)) return false;
        }
        return true;
    }
    return __gphp_ext('valid', [base64_encode($value)]);
}
function mb_strlen(string $string, ?string $encoding = null): int {
    __gphp_utf8($encoding);
    return __gphp_ext('strlen', [base64_encode($string)]);
}
function mb_substr(string $string, int $start, ?int $length = null, ?string $encoding = null): string {
    __gphp_utf8($encoding);
    return __gphp_ext('substr', [base64_encode($string), (string)$start, (string)$length]);
}
function mb_strpos(string $haystack, string $needle, int $offset = 0, ?string $encoding = null) {
    __gphp_utf8($encoding);
    return __gphp_ext('strpos', [base64_encode($haystack), (string)$offset, $needle]);
}
function mb_substr_count(string $haystack, string $needle, ?string $encoding = null): int {
    __gphp_utf8($encoding);
    return __gphp_ext('count', [base64_encode($haystack), $needle]);
}
function mb_strtolower(string $string, ?string $encoding = null): string {
    __gphp_utf8($encoding);
    return __gphp_ext('lower', [base64_encode($string)]);
}
function mb_strtoupper(string $string, ?string $encoding = null): string {
    __gphp_utf8($encoding);
    return __gphp_ext('upper', [base64_encode($string)]);
}
function iconv_strlen(string $string, ?string $encoding = null) {
    return mb_strlen($string, $encoding);
}
function iconv_substr(string $string, int $offset, ?int $length = null, ?string $encoding = null) {
    return mb_substr($string, $offset, $length, $encoding);
}
function iconv_strpos(string $haystack, string $needle, int $offset = 0, ?string $encoding = null) {
    return mb_strpos($haystack, $needle, $offset, $encoding);
}
function ctype_alnum(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'alnum']); }
function ctype_alpha(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'alpha']); }
function ctype_cntrl(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'cntrl']); }
function ctype_digit(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'digit']); }
function ctype_graph(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'graph']); }
function ctype_lower(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'lower']); }
function ctype_print(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'print']); }
function ctype_punct(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'punct']); }
function ctype_space(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'space']); }
function ctype_upper(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'upper']); }
function ctype_xdigit(string $text): bool { return __gphp_ext('ctype', [base64_encode($text), 'xdigit']); }
function bcadd(string $num1, string $num2, ?int $scale = null) {
    return __gphp_ext('add', [base64_encode($num1), $num2, (string)($scale ?? 0)]);
}
function bcsub(string $num1, string $num2, ?int $scale = null) {
    return __gphp_ext('sub', [base64_encode($num1), $num2, (string)($scale ?? 0)]);
}
function bcmul(string $num1, string $num2, ?int $scale = null) {
    return __gphp_ext('mul', [base64_encode($num1), $num2, (string)($scale ?? 0)]);
}
function bcdiv(string $num1, string $num2, ?int $scale = null) {
    return __gphp_ext('div', [base64_encode($num1), $num2, (string)($scale ?? 0)]);
}
function bcmod(string $num1, string $num2, ?int $scale = null) {
    return __gphp_ext('mod', [base64_encode($num1), $num2, (string)($scale ?? 0)]);
}
function bccomp(string $num1, string $num2, ?int $scale = null) {
    return __gphp_ext('comp', [base64_encode($num1), $num2, (string)($scale ?? 0)]);
}
const ZLIB_ENCODING_RAW = -15, ZLIB_ENCODING_GZIP = 31, ZLIB_ENCODING_DEFLATE = 15;
function __gphp_compress($data, $level, $encoding) {
    $op = match ($encoding) {
        ZLIB_ENCODING_RAW => 'deflate',
        ZLIB_ENCODING_GZIP => 'gzip',
        ZLIB_ENCODING_DEFLATE => 'zlib',
        default => throw new ValueError('Unsupported compression encoding'),
    };
    return __gphp_bytes($op, $data, (string)$level);
}
function gzencode(string $data, int $level = -1, int $encoding = ZLIB_ENCODING_GZIP) {
    return __gphp_compress($data, $level, $encoding);
}
function gzcompress(string $data, int $level = -1, int $encoding = ZLIB_ENCODING_DEFLATE) {
    return __gphp_compress($data, $level, $encoding);
}
function gzdeflate(string $data, int $level = -1, int $encoding = ZLIB_ENCODING_RAW) {
    return __gphp_compress($data, $level, $encoding);
}
function gzdecode(string $data, int $max_length = 0) {
    return __gphp_bytes('gunzip', $data, (string)$max_length);
}
function gzuncompress(string $data, int $max_length = 0) {
    return __gphp_bytes('uncompress', $data, (string)$max_length);
}
function gzinflate(string $data, int $max_length = 0) {
    return __gphp_bytes('inflate', $data, (string)$max_length);
}
const OPENSSL_RAW_DATA = 1;
function openssl_digest(string $data, string $digest_algo, bool $binary = false) {
    $hash = __gphp_bytes('digest', $data, $digest_algo);
    return $binary || $hash === false ? $hash : bin2hex($hash);
}
function openssl_random_pseudo_bytes(int $length, &$strong_result = null) {
    $bytes = __gphp_bytes('random', '', (string)$length);
    $strong_result = true;
    return $bytes;
}
function openssl_get_cipher_methods(bool $aliases = false): array {
    return ['aes-128-gcm', 'aes-192-gcm', 'aes-256-gcm'];
}
function openssl_cipher_iv_length(string $cipher_algo) {
    return in_array(strtolower($cipher_algo), openssl_get_cipher_methods(), true) ? 12 : false;
}
function openssl_encrypt(string $data, string $cipher_algo, string $passphrase, int $options = 0,
                         string $iv = '', &$tag = null, string $aad = '', int $tag_length = 16) {
    if ($tag_length !== 16 || ($options & ~OPENSSL_RAW_DATA)) return false;
    $result = __gphp_ext('encrypt', [base64_encode($data), $cipher_algo, base64_encode($passphrase),
        base64_encode($iv), base64_encode($aad), '']);
    if ($result === false) return false;
    $tag = base64_decode($result[1], true);
    return $options ? base64_decode($result[0], true) : $result[0];
}
function openssl_decrypt(string $data, string $cipher_algo, string $passphrase, int $options = 0,
                         string $iv = '', ?string $tag = null, string $aad = '') {
    if ($options & ~OPENSSL_RAW_DATA) return false;
    if (!$options) $data = base64_decode($data, true);
    if ($data === false || $tag === null) return false;
    return __gphp_bytes('decrypt', $data, $cipher_algo, base64_encode($passphrase),
        base64_encode($iv), base64_encode($aad), base64_encode($tag));
}
function iconv(string $from_encoding, string $to_encoding, string $string) {
    return __gphp_bytes('iconv', $string, $from_encoding, $to_encoding);
}
const FILEINFO_MIME_TYPE = 16;
final class finfo {
    public function __construct(int $flags = FILEINFO_MIME_TYPE, ?string $magic_database = null) {
        if ($flags !== FILEINFO_MIME_TYPE || $magic_database !== null) {
            throw new ValueError('Only MIME type detection is available');
        }
    }
    public function buffer(string $string, int $flags = 0) {
        if ($flags !== 0 && $flags !== FILEINFO_MIME_TYPE) return false;
        return explode(';', __gphp_ext('mime', [base64_encode(substr($string, 0, 512))]))[0];
    }
    public function file(string $filename, int $flags = 0) {
        $data = file_get_contents($filename, false, null, 0, 512);
        return $data === false ? false : $this->buffer($data, $flags);
    }
}
function mime_content_type(string $filename) { return (new finfo(FILEINFO_MIME_TYPE))->file($filename); }
function finfo_open(int $flags = FILEINFO_MIME_TYPE, ?string $magic_database = null) { return new finfo($flags, $magic_database); }
function finfo_file(finfo $finfo, string $filename, int $flags = 0) { return $finfo->file($filename, $flags); }
function finfo_buffer(finfo $finfo, string $string, int $flags = 0) { return $finfo->buffer($string, $flags); }

final class ZipArchive {
    const CREATE = 1, EXCL = 2, OVERWRITE = 8, RDONLY = 16;
    private array $entries = [];
    private ?string $path = null;
    private bool $dirty = false;
    private bool $readonly = false;
    public int $numFiles = 0;

    public function open(string $filename, int $flags = 0) {
        if ($this->path !== null || ($flags & ~27)) return false;
        $exists = is_file($filename);
        if (($exists && ($flags & self::EXCL)) || (!$exists && !($flags & self::CREATE))) return false;
        $this->readonly = (bool)($flags & self::RDONLY);
        $this->dirty = !$exists || ($flags & self::OVERWRITE);
        if ($this->dirty && $this->readonly) return false;
        $this->entries = [];
        if (!$this->dirty) {
            $raw = file_get_contents($filename, false, null, 0, 4194305);
            if ($raw === false || strlen($raw) > 4194304) return false;
            $items = __gphp_ext('unzip', [base64_encode($raw)]);
            if ($items === false) return false;
            foreach ($items as $item) $this->entries[$item->Name] = $item->Data;
        }
        $this->path = $filename;
        $this->numFiles = count($this->entries);
        return true;
    }
    public function addFromString(string $name, string $content) {
        if ($this->path === null || $this->readonly || strlen($content) > 4194304) return false;
        if ($name === '' || strlen($name) > 1024 || strpbrk($name, "\0:\\") !== false) return false;
        foreach (explode('/', $name) as $part) if (in_array($part, ['', '.', '..'], true)) return false;
        if ($this->numFiles >= 256 && !isset($this->entries[$name])) return false;
        $this->entries[$name] = base64_encode($content);
        $this->numFiles = count($this->entries);
        $this->dirty = true;
        return true;
    }
    public function getFromName(string $name) {
        return isset($this->entries[$name]) ? base64_decode($this->entries[$name], true) : false;
    }
    public function getNameIndex(int $index) {
        $names = array_keys($this->entries);
        return isset($names[$index]) ? (string)$names[$index] : false;
    }
    public function getFromIndex(int $index) {
        $name = $this->getNameIndex($index);
        return $name === false ? false : $this->getFromName($name);
    }
    public function close() {
        if ($this->path === null) return false;
        if ($this->dirty) {
            $files = [];
            foreach ($this->entries as $name => $data) $files[] = ['Name'=>(string)$name, 'Data'=>$data];
            $json = json_encode($files, JSON_THROW_ON_ERROR | JSON_UNESCAPED_SLASHES);
            if (strlen($json) > 4194304) return false;
            $raw = __gphp_bytes('zip', $json);
            if ($raw === false || file_put_contents($this->path, $raw) !== strlen($raw)) return false;
        }
        $this->entries = [];
        $this->numFiles = 0;
        $this->path = null;
        return true;
    }
}

final class GMP implements Stringable {
    public function __construct(private string $value) {}
    public function __toString(): string { return $this->value; }
}
function gmp_init(string|int $num, int $base = 0): GMP {
    return new GMP(__gphp_ext('gmp_init', [base64_encode((string)$num), (string)$base]));
}
function gmp_strval(GMP|string|int $num, int $base = 10): string {
    return __gphp_ext('gmp_strval', [base64_encode((string)$num), (string)$base]);
}
function gmp_import(string $data): GMP {
    return new GMP(__gphp_ext('gmp_import', [base64_encode($data), '']));
}
function gmp_export(GMP|string|int $num): string {
    return __gphp_bytes('gmp_export', (string)$num, '');
}
function gmp_fact(GMP|string|int $num): GMP {
    return new GMP(__gphp_ext('gmp_fact', [base64_encode((string)$num), '']));
}
function gmp_cmp($num1, $num2): int {
    return __gphp_ext('gmp_cmp', [base64_encode((string)$num1), (string)$num2]);
}
function gmp_add($num1, $num2): GMP {
    return new GMP(__gphp_ext('gmp_add', [base64_encode((string)$num1), (string)$num2]));
}
function gmp_sub($num1, $num2): GMP {
    return new GMP(__gphp_ext('gmp_sub', [base64_encode((string)$num1), (string)$num2]));
}
function gmp_mul($num1, $num2): GMP {
    return new GMP(__gphp_ext('gmp_mul', [base64_encode((string)$num1), (string)$num2]));
}
function gmp_pow($num, int $exponent): GMP {
    return new GMP(__gphp_ext('gmp_pow', [base64_encode((string)$num), (string)$exponent]));
}

final class GdImage {
    public string $pixels;
    public function __construct(public readonly int $width, public readonly int $height, ?string $pixels = null) {
        if ($width < 1 || $height < 1 || $width > 8192 || $height > 8192 || $width * $height > 524288) {
            throw new ValueError('Image exceeds the Pure Go pixel limit');
        }
        $this->pixels = $pixels ?? str_repeat("\0\0\0\xff", $width * $height);
    }
    public function output(string $type, $file, int $quality): bool {
        $data = __gphp_bytes($type, $this->pixels, (string)$this->width, (string)$this->height, (string)$quality);
        if ($data === false) return false;
        if ($file === null) { echo $data; return true; }
        if (is_resource($file)) return fwrite($file, $data) === strlen($data);
        return file_put_contents($file, $data) === strlen($data);
    }
}
function imagecreatetruecolor(int $width, int $height): GdImage { return new GdImage($width, $height); }
function imagecreatefromstring(string $data) {
    $image = __gphp_ext('decode', [base64_encode($data)]);
    if ($image === false) return false;
    return new GdImage($image[0], $image[1], base64_decode($image[2], true));
}
function imagesx(GdImage $image): int { return $image->width; }
function imagesy(GdImage $image): int { return $image->height; }
function imagecolorallocate(GdImage $image, int $red, int $green, int $blue) {
    if (min($red,$green,$blue) < 0 || max($red,$green,$blue) > 255) throw new ValueError('Invalid RGB color');
    return ($red << 16) | ($green << 8) | $blue;
}
function imagesetpixel(GdImage $image, int $x, int $y, int $color): bool {
    if ($x < 0 || $y < 0 || $x >= $image->width || $y >= $image->height) return false;
    $i = 4 * ($y * $image->width + $x);
    $image->pixels[$i] = chr(($color >> 16) & 255);
    $image->pixels[$i + 1] = chr(($color >> 8) & 255);
    $image->pixels[$i + 2] = chr($color & 255);
    $image->pixels[$i + 3] = "\xff";
    return true;
}
function imagecolorat(GdImage $image, int $x, int $y) {
    if ($x < 0 || $y < 0 || $x >= $image->width || $y >= $image->height) return false;
    $i = 4 * ($y * $image->width + $x);
    return (ord($image->pixels[$i]) << 16) | (ord($image->pixels[$i+1]) << 8) | ord($image->pixels[$i+2]);
}
function imagepng(GdImage $image, $file = null, int $quality = -1): bool {
    return $image->output('png', $file, $quality);
}
function imagejpeg(GdImage $image, $file = null, int $quality = -1): bool {
    return $image->output('jpeg', $file, $quality);
}
