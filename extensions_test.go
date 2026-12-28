package php_test

import (
	"os"
	"testing"
	"testing/fstest"

	php "github.com/syumai/go-php"
)

func TestPDOSQLiteAndOpenSSL(t *testing.T) {
	p, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	result, err := p.Eval(t.Context(), `
$db = new PDO('sqlite::memory:');
$db->exec('CREATE TABLE posts(id INTEGER PRIMARY KEY, title TEXT UNIQUE)');
$stmt = $db->prepare('INSERT INTO posts(title) VALUES (?)');
$stmt->execute(['東京']);
$db->beginTransaction();
$stmt->execute(['rollback']);
$db->rollBack();
$rows = $db->query('SELECT title FROM posts')->fetchAll(PDO::FETCH_COLUMN);
$key = str_repeat("K", 32);
$iv = str_repeat("I", 16);
$encrypted = openssl_encrypt('cookie', 'aes-256-cbc', $key, 0, $iv);
$plain = openssl_decrypt($encrypted, 'aes-256-cbc', $key, 0, $iv);
$bytes = openssl_random_pseudo_bytes(32, $strong);
echo json_encode([PDO::getAvailableDrivers(), $rows, $encrypted, $plain, $strong, strlen($bytes), $bytes !== openssl_random_pseudo_bytes(32)], JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
`)
	if err != nil || result.Error != nil || result.Stderr != "" || result.Stdout != `[["sqlite"],["東京"],"YSIgT/lPmtmCtl7bnSjCnQ==","cookie",true,32,true]` {
		t.Fatal(result, err)
	}
}

func TestOpenSSLSign(t *testing.T) {
	p, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	result, err := p.Eval(t.Context(), `
 $key=openssl_pkey_new(["private_key_bits"=>2048]);
 $public=openssl_pkey_get_details($key)["key"];
 echo (int)openssl_sign("test", $signature, $key, OPENSSL_ALGO_SHA256);
 echo openssl_verify("test", $signature, $public, OPENSSL_ALGO_SHA256);
 echo openssl_verify("other", $signature, $public, OPENSSL_ALGO_SHA256);
 `)
	if err != nil || result.Error != nil || result.Stderr != "" || result.Stdout != "110" {
		t.Fatal(result, err)
	}
}

// A file-backed transaction survives closing the entire interpreter.
func TestSQLiteReopen(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ src, want string }{
		{`$db->exec("CREATE TABLE posts (title TEXT)");
     $db->beginTransaction();
     $db->exec("INSERT INTO posts VALUES ('first')");
     $db->commit();`, ""},
		{`echo $db->query("SELECT title FROM posts")->fetchColumn();`, "first"},
	} {
		p, err := php.New(php.Config{Root: root})
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.Eval(t.Context(), `$db=new PDO('sqlite:/posts.db');`+tc.src)
		closeErr := p.Close()
		if err != nil || closeErr != nil || r.Error != nil || r.Stderr != "" || r.Stdout != tc.want {
			t.Fatal(r, err, closeErr)
		}
	}
}

func TestArgon2(t *testing.T) {
	p, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	r, err := p.Eval(t.Context(), `
foreach ([PASSWORD_ARGON2I, PASSWORD_ARGON2ID] as $algo) {
    $options = ['memory_cost' => 1024, 'time_cost' => 2, 'threads' => 2];
    $hash = password_hash('example', $algo, $options);
    $info = password_get_info($hash);
    if ($info['algoName'] !== $algo || $info['options'] != $options ||
        !password_verify('example', $hash) || password_verify('other', $hash) ||
        password_needs_rehash($hash, $algo, $options) ||
        !password_needs_rehash($hash, $algo, ['threads' => 1] + $options)) {
        throw new Exception('Unexpected password API result');
    }
    echo $algo, " ";
}`)
	if err != nil || r.Error != nil || r.Stderr != "" || r.Stdout != "argon2i argon2id " {
		t.Fatal(r, err)
	}
}

func TestFreeType(t *testing.T) {
	font, err := os.ReadFile("testdata/Tuffy.ttf")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"fonts/Tuffy.ttf": {Data: font}}
	image, err := php.PrepareFS(t.Context(), files)
	if err != nil {
		t.Fatal(err)
	}
	for _, cfg := range []php.Config{{FS: files}, {Image: image}} {
		p, err := php.New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.Eval(t.Context(), `
$font = '/fonts/Tuffy.ttf';
$box = imageftbbox(20, 0, $font, 'Hello');
$im = imagecreatetruecolor(140, 60);
$white = imagecolorallocate($im, 255, 255, 255);
$bounds = imagettftext($im, 20, 0, 10, 40, $white, $font, 'Hello');
if (count($box) !== 8 || $box[2] <= $box[0] || $bounds[2] <= $bounds[0]) {
    throw new Exception('Invalid glyph bounds');
}
for ($y = 0; $y < 60; $y++) {
    for ($x = 0; $x < 140; $x++) {
        if (imagecolorat($im, $x, $y) !== 0) {
            echo 'drawn';
            break 2;
        }
    }
}`)
		closeErr := p.Close()
		if err != nil || closeErr != nil || r.Error != nil || r.Stderr != "" || r.Stdout != "drawn" {
			t.Fatal(r, err, closeErr)
		}
	}
}

func TestIntlAndGMP(t *testing.T) {
	p, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	r, err := p.Eval(t.Context(), `
if (!extension_loaded('intl') || !extension_loaded('gmp')
    || !defined('INTL_ICU_VERSION') || !defined('GMP_VERSION')
    || Normalizer::normalize("e\u{301}") !== 'é'
    || grapheme_strlen("A👩‍💻") !== 2
    || idn_to_ascii('bücher.de') !== 'xn--bcher-kva.de'
    || (new Collator('sv_SE'))->compare('Ö', 'Z') <= 0
    || (new NumberFormatter('de_DE', NumberFormatter::DECIMAL))->format(1234.5) !== '1.234,5'
    || (new IntlDateFormatter('ja_JP', 0, 0, 'UTC', null, 'yyyy年MM月dd日'))->format(0) !== '1970年01月01日'
    || transliterator_transliterate('Any-Latin; Latin-ASCII', 'Été') !== 'Ete'
    || gmp_strval(gmp_init('18446744073709551616') + 42) !== '18446744073709551658'
    || gmp_strval(gmp_fact(25)) !== '15511210043330985984000000'
    || gmp_strval(gmp_import(gmp_export(gmp_pow(2, 80)))) !== '1208925819614629174706176') {
    throw new Exception('ICU or GMP check failed');
}
echo "ok";`)
	if err != nil || r.Error != nil || r.Stdout != "ok" || r.Stderr != "" {
		t.Fatal(r, err)
	}
}

func TestArchiveAndTextExtensions(t *testing.T) {
	root := t.TempDir()
	p, err := php.New(php.Config{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	result, err := p.Eval(t.Context(), `
foreach (['zip', 'fileinfo', 'iconv'] as $ext) {
    if (!(new ReflectionExtension($ext))->isPersistent()) throw new Exception($ext);
}
$zip = new ZipArchive();
if ($zip->open('/test.zip', ZipArchive::CREATE) !== true) throw new Exception('create');
$zip->addFromString('files/title.txt', iconv('UTF-8', 'UTF-16LE', '東京'));
if (!$zip->close()) throw new Exception('commit');
if ($zip->open('/test.zip') !== true) throw new Exception('reopen');
$zip->addFromString('files/data', '%PDF-1.7');
if (!$zip->close()) throw new Exception('update');
if ($zip->open('/test.zip') !== true || !$zip->extractTo('/result')) throw new Exception('extract');
$zip->close();
$title = iconv('UTF-16LE', 'UTF-8', file_get_contents('/result/files/title.txt'));
echo $title, ':', iconv_strlen($title, 'UTF-8'), ':',
     (new finfo(FILEINFO_MIME_TYPE))->file('/result/files/data');
`)
	if err != nil || result.Error != nil || result.Stderr != "" || result.Stdout != "東京:2:application/pdf" {
		t.Fatal(result, err)
	}
}

func TestSQLite3Extension(t *testing.T) {
	p, err := php.New(php.Config{Root: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	result, err := p.Eval(t.Context(), `
$db = new SQLite3('/db.sqlite');
$db->exec('CREATE TABLE posts (title TEXT)');
$insert = $db->prepare('INSERT INTO posts VALUES (:title)');
$insert->bindValue(':title', '東京', SQLITE3_TEXT);
$insert->execute()->finalize();
$insert->close();
$db->close();
$pdo = new PDO('sqlite:/db.sqlite');
if (SQLite3::version()['versionString'] !== $pdo->getAttribute(PDO::ATTR_SERVER_VERSION)) {
    throw new Exception('SQLite versions differ');
}
echo $pdo->query('SELECT title FROM posts')->fetchColumn();
`)
	if err != nil || result.Error != nil || result.Stderr != "" || result.Stdout != "東京" {
		t.Fatal(result, err)
	}
}
