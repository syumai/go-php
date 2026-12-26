<?php
// This fixture exercises core bootstrap and rendering without a database.
// All hosts use exactly the same in-memory PHP sources and site options.
define('ABSPATH', 'wpbench://core/');
define('WP_CONTENT_DIR', ABSPATH.'wp-content');
define('WP_HOME', 'https://example.org');
define('WP_SITEURL', WP_HOME);
define('WP_DEBUG', false);
define('WP_DISABLE_FATAL_ERROR_HANDLER', true);
define('DISABLE_WP_CRON', true);
define('DISALLOW_FILE_MODS', true);
define('WP_HTTP_BLOCK_EXTERNAL', true);
$table_prefix = 'wp_';
$_SERVER = [
    'HTTP_HOST'=>'example.org', 'SERVER_NAME'=>'example.org', 'HTTPS'=>'on',
    'SERVER_PORT'=>'443', 'REQUEST_URI'=>'/', 'SERVER_PROTOCOL'=>'HTTP/1.1',
    'REQUEST_METHOD'=>'GET', 'PHP_SELF'=>'/index.php', 'SCRIPT_NAME'=>'/index.php',
    'SCRIPT_FILENAME'=>'/index.php', 'DOCUMENT_ROOT'=>'/',
];

class BenchStream {
    public $context;
    public static $files = [/*FILES*/];
    public static $used = [];
    private $data, $pos = 0;
    private function key($url) {
        $parts = [];
        foreach (explode('/', substr($url, strlen(ABSPATH))) as $part) {
            if ($part === '..') array_pop($parts);
            elseif ($part !== '' && $part !== '.') $parts[] = $part;
        }
        return implode('/', $parts);
    }
    function stream_open($path, $mode, $options, &$opened_path) {
        $name = $this->key($path);
        if (!isset(self::$files[$name])) return false;
        self::$used[$name] = true;
        $this->data = base64_decode(self::$files[$name]);
        $opened_path = ABSPATH.$name;
        return true;
    }
    function stream_stat() { return ['size'=>strlen($this->data),'mode'=>0100444,'mtime'=>1700000000]; }
    function stream_eof() { return $this->pos >= strlen($this->data); }
    function stream_tell() { return $this->pos; }
    function stream_read($count) {
        $chunk = substr($this->data, $this->pos, $count);
        $this->pos += strlen($chunk);
        return $chunk;
    }
    function stream_set_option($option, $a, $b) { return false; }
    function url_stat($path, $flags) {
        $name = $this->key($path);
        if (isset(self::$files[$name])) {
            self::$used[$name] = true;
            return ['mode'=>0100444,'mtime'=>1700000000,'size'=>strlen(self::$files[$name])];
        }
        if (in_array($name, ['', 'wp-includes', 'wp-content'])) return ['mode'=>0040555,'mtime'=>1700000000];
        return false;
    }
}
stream_wrapper_register('wpbench', BenchStream::class);
BenchStream::$files['wp-content/db.php'] = base64_encode(<<<'DB'
<?php
class BenchDB extends wpdb {
    function __construct() { $this->ready = true; $this->charset = 'utf8mb4'; }
    function _real_escape($value) { return addslashes($value); }
    function db_version() { return '8.0'; }
    function db_server_info() { return '8.0'; }
    function query($query) { $this->last_result = []; return 0; }
}
$wpdb = new BenchDB();
add_filter('pre_wp_load_alloptions', function() {
    return [
        'siteurl'=>WP_HOME,'home'=>WP_HOME,'blogname'=>'Bench','blog_charset'=>'UTF-8',
        'template'=>'demo','stylesheet'=>'demo','active_plugins'=>'a:0:{}',
        'timezone_string'=>'UTC','date_format'=>'F j, Y','gmt_offset'=>'0',
        'posts_per_page'=>'10','permalink_structure'=>'','db_version'=>'60717',
        'WPLANG'=>'','users_can_register'=>'0',
    ];
});
DB);
require ABSPATH.'wp-settings.php';
$post = new WP_Post((object)[
    'ID'=>1, 'post_status'=>'publish', 'post_type'=>'post', 'post_title'=>'One article',
    'post_content'=>str_repeat("Read this paragraph about WordPress.\n\n", 20),
]);
$content = apply_filters('the_content', $post->post_content);
if (substr_count($content, '<p>') !== 20) throw new RuntimeException('Unexpected post');
echo $wp_version, ':', hash('sha256', '<h1>'.esc_html($post->post_title).'</h1>'.$content);
