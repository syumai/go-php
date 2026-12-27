package php_test

import (
	"errors"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	php "github.com/syumai/go-php"
)

func TestTemporaryDirectory(t *testing.T) {
	root := t.TempDir()
	image, err := php.PrepareFS(t.Context(), fstest.MapFS{"index.php": {Data: []byte("hello")}})
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]php.Config{
		"empty": {},
		"cli":   {Root: root, Env: []string{"GPHP_CLI=1", "TMPDIR=/missing/host/tmp/"}},
		"root":  {Root: root},
		"image": {Image: image},
		"fs":    {FS: fstest.MapFS{}},
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				p, err := php.New(cfg)
				if err != nil {
					t.Fatal(err)
				}
				r, err := p.Eval(t.Context(), `
 $dir = sys_get_temp_dir();
 if ($dir !== '/tmp' || !in_array('tmp', scandir('/')) || file_exists('/tmp/stale')) throw new Exception('unexpected temp directory');
 $f = tempnam($dir, 'test');
 file_put_contents($f,'hello');
 mkdir('/tmp/sub');
 rename($f,'/tmp/sub/file');
 echo file_get_contents('/tmp/sub/file');
 unlink('/tmp/sub/file');
 rmdir('/tmp/sub');
 file_put_contents('/tmp/stale','one');
 $stream=tmpfile();
 fwrite($stream,' temp');
 rewind($stream);
 echo stream_get_contents($stream);
 fclose($stream);`)
				closeErr := p.Close()
				if err != nil || closeErr != nil || r.Stdout != "hello temp" || r.Stderr != "" || r.Error != nil {
					t.Fatal(r, err, closeErr)
				}
			}
		})
	}
	if _, err := os.Stat(root + "/tmp"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("guest tmp leaked", err)
	}
}

func TestApplicationTempDir(t *testing.T) {
	for _, dir := range []string{"/tmp", "/scratch"} {
		cfg := php.Config{FS: fstest.MapFS{dir[1:] + "/file": {Data: []byte("app")}}}
		if dir != "/tmp" {
			cfg.Env = []string{"TMPDIR=" + dir}
		}
		p, err := php.New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.Eval(t.Context(), `echo file_get_contents(sys_get_temp_dir().'/file');`)
		p.Close()
		if err != nil || r.Stdout != "app" || r.Error != nil {
			t.Fatal(r, err)
		}
	}
}
