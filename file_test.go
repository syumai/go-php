package php_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	php "github.com/syumai/go-php"
)

func TestRunFile(t *testing.T) {
	files := fstest.MapFS{
		"public/index.php":    {Data: []byte(`<?php declare(strict_types=1); require __DIR__.'/../vendor/autoload.php'; echo __FILE__,":",$argc,":",$argv[1],":",getenv('KEY'),":",file_get_contents("asset");`)},
		"vendor/autoload.php": {Data: []byte(`<?php echo 'hello';`)},
		"asset":               {Data: []byte("ok")},
	}
	root := t.TempDir()
	for name, f := range files {
		if strings.Contains(name, "/") {
			os.MkdirAll(root+"/"+strings.Split(name, "/")[0], 0755)
		}
		if err := os.WriteFile(root+"/"+name, f.Data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, cfg := range []php.Config{{FS: files}, {Root: root}} {
		cfg.Env = []string{"KEY=val"}
		ctx := t.Context()
		r, err := php.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close(ctx)
		res, err := r.RunFile(ctx, "public/index.php", "'test")
		if err != nil || res.Stdout != "hello/public/index.php:2:'test:val:ok" || res.Stderr != "" {
			t.Errorf("%+v %v", res, err)
		}
	}
}

func TestCLI(t *testing.T) {
	ctx := t.Context()
	r, err := php.NewWithConfig(ctx, php.Config{FS: fstest.MapFS{"cli.php": {Data: []byte(`<?php echo PHP_SAPI,":",fgets(STDIN); exit(42);`)}}, Env: []string{"GPHP_CLI=1"}, Stdin: strings.NewReader("hello")})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close(ctx)
	res, err := r.RunFile(ctx, "cli.php")
	if err != nil || res.ExitCode() != 42 || res.Stdout != "cli:hello" {
		t.Fatal(res, err)
	}
}

func TestApplicationBindings(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	if err := os.WriteFile(root+"/start.php", []byte(`<?php declare(strict_types=1); file_put_contents('output',from_go());`), 0600); err != nil {
		t.Fatal(err)
	}
	rt, err := php.NewWithConfig(ctx, php.Config{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	if err := rt.Bind("from_go", func(context.Context, []php.Value) (php.Value, error) { return php.ValueOf("value"), nil }); err != nil {
		t.Fatal(err)
	}
	res, err := rt.RunFile(ctx, "start.php")
	if err != nil || res.Status != 0 || res.Stderr != "" {
		t.Fatal(res, err)
	}
	if b, err := os.ReadFile(root + "/output"); err != nil || string(b) != "value" {
		t.Fatal(string(b), err)
	}
	for _, name := range []string{"go-request", "go-response"} {
		if _, err := os.Stat(root + "/" + name); !os.IsNotExist(err) {
			t.Fatal(name, err)
		}
	}
	if _, err := rt.RunFile(ctx, "../start.php"); err == nil {
		t.Fatal("accepted parent path")
	}
}

func TestRequestLocalFiles(t *testing.T) {
	ctx := t.Context()
	rt, err := php.NewWithConfig(ctx, php.Config{FS: fstest.MapFS{"start.php": {Data: []byte(`<?php echo file_exists("cache")?"old":"new";file_put_contents("cache","cached");`)}}})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	for range 2 {
		res, err := rt.RunFile(ctx, "start.php")
		if err != nil || res.Stdout != "new" || res.Stderr != "" {
			t.Fatal(res, err)
		}
	}
}

func TestImage(t *testing.T) {
	ctx := t.Context()
	src := fstest.MapFS{
		"dir/value": {Data: []byte("original")},
		"main.php": {Data: []byte(`<?php
 if (@file_put_contents("dir/value","bad")!==false || @unlink("dir/value") ||
 @rename("dir/value","changed") || @mkdir("made") || @chmod("dir/value",0777) ||
 @file_put_contents("new","bad")!==false) throw new Exception("unexpected write");
 echo file_get_contents("dir/value");`)},
	}
	image, err := php.PrepareFS(ctx, src)
	if err != nil {
		t.Fatal(err)
	}
	src["dir/value"].Data[0] = 'X'
	if _, err := php.NewWithConfig(ctx, php.Config{Image: image, FS: src}); err == nil {
		t.Fatal("conflicting filesystems")
	}
	rt, err := php.NewWithConfig(ctx, php.Config{Image: image})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rt.Close(context.Background()) })
	for range 4 {
		t.Run("read", func(t *testing.T) {
			t.Parallel()
			r, err := rt.RunFile(t.Context(), "main.php")
			if err != nil || r.Status != 0 || r.Stdout != "original" || r.Stderr != "" {
				t.Error(r, err)
			}
		})
	}
}

func TestTemporaryFile(t *testing.T) {
	ctx := t.Context()
	for _, cfg := range []php.Config{{Root: t.TempDir()}, {FS: fstest.MapFS{}}} {
		rt, err := php.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close(ctx)
		r, err := rt.Run(ctx, `<?php
 mkdir('/cache');
 $a=tempnam('/cache','view');
 $b=tempnam('/cache','view');
 if ($a===$b || dirname($a)!=='/cache' || dirname($b)!=='/cache') throw new Exception('bad temporary path');
 file_put_contents($a, 'compiled');
 rename($a, '/cache/view.php');
 echo file_get_contents('/cache/view.php');
 unlink($b);`)
		if err != nil || r.Status != 0 || r.Stdout != "compiled" || r.Stderr != "" {
			t.Fatalf("%+v %v", r, err)
		}
	}
}

func TestCLIStandardStreams(t *testing.T) {
	ctx := t.Context()
	var output strings.Builder
	rt, err := php.NewWithConfig(ctx, php.Config{
		Env: []string{"GPHP_CLI=1"}, Stdin: strings.NewReader("hello"), Stdout: &output,
		FS: fstest.MapFS{"bin/tool": {Data: []byte(`#!/usr/bin/env php
<?php
fclose(fopen("php://stdin","r"));
fclose(fopen("php://stdout","w"));
file_put_contents("php://stdout",stream_get_contents(STDIN));
echo "done";`)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	got, err := rt.RunFile(ctx, "bin/tool")
	if err != nil || got.Status != 0 || got.Stderr != "" || got.Stdout != "done" || output.String() != "hello" {
		t.Fatalf("%+v output=%q err=%v", got, output.String(), err)
	}
}

func TestPrepend(t *testing.T) {
	ctx := t.Context()
	rt, err := php.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	for _, doc := range []string{"<?php $n=1; ?>", "<?php $n++; ?>"} {
		if err := rt.Prepend(doc); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		result, err := rt.Run(ctx, "<?= $n ?>")
		if err != nil || result.Stdout != "2" {
			t.Fatalf("%+v %v", result, err)
		}
	}
}
