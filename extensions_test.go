package php_test

import (
	php "github.com/syumai/go-php"
	"testing"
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
