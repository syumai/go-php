package php_test

import (
	"context"
	"errors"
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
		var output, diagnostics strings.Builder
		cfg.Stdout, cfg.Stderr = &output, &diagnostics
		cfg.Env = []string{"KEY=val"}
		ctx := t.Context()
		r, err := php.New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		err = r.RunFile(ctx, "public/index.php", []string{"'test"})
		if err != nil || output.String() != "hello/public/index.php:2:'test:val:ok" || diagnostics.Len() != 0 {
			t.Errorf("%s %s %v", output.String(), diagnostics.String(), err)
		}
	}
}

func TestCLI(t *testing.T) {
	ctx := t.Context()
	var out strings.Builder
	r, err := php.New(php.Config{Stdout: &out, FS: fstest.MapFS{"cli.php": {Data: []byte(`<?php echo PHP_SAPI,":",fgets(STDIN); exit(42);`)}}, Env: []string{"GPHP_CLI=1"}, Stdin: strings.NewReader("hello")})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	err = r.RunFile(ctx, "cli.php", nil)
	code, ok := php.ExitCode(err)
	if !ok || code != 42 || out.String() != "cli:hello" {
		t.Fatal(err)
	}
}

func TestApplicationBindings(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	if err := os.WriteFile(root+"/start.php", []byte(`<?php declare(strict_types=1); file_put_contents('output',from_go());`), 0600); err != nil {
		t.Fatal(err)
	}
	rt, err := php.New(php.Config{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := rt.Bind("from_go", func(context.Context, []php.Value) (php.Value, error) { return php.ValueOf("value"), nil }); err != nil {
		t.Fatal(err)
	}
	err = rt.RunFile(ctx, "start.php", nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(root + "/output"); err != nil || string(b) != "value" {
		t.Fatal(string(b), err)
	}
	for _, name := range []string{"go-request", "go-response"} {
		if _, err := os.Stat(root + "/" + name); !os.IsNotExist(err) {
			t.Fatal(name, err)
		}
	}
	if err := rt.RunFile(ctx, "../start.php", nil); err == nil {
		t.Fatal("accepted parent path")
	}
}

func TestRequestLocalFiles(t *testing.T) {
	ctx := t.Context()
	files := fstest.MapFS{"start.php": {Data: []byte(`<?php echo file_exists("cache")?"old":"new"; file_put_contents("cache","cached"); $n++;`)}}
	for range 2 {
		var out strings.Builder
		rt, err := php.New(php.Config{FS: files, Stdout: &out})
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		if r, err := rt.Eval(ctx, "$n=40;"); err != nil || r.Error != nil {
			t.Fatal(r, err)
		}
		for range 2 {
			if err := rt.RunFile(ctx, "start.php", nil); err != nil {
				t.Fatal(err)
			}
		}
		if r, err := rt.Eval(ctx, "echo $n;"); err != nil || r.Stdout != "42" || out.String() != "newold" {
			t.Fatal(r, err, out.String())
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
	if _, err := php.New(php.Config{Image: image, FS: src}); err == nil {
		t.Fatal("conflicting filesystems")
	}
	for range 4 {
		t.Run("read", func(t *testing.T) {
			t.Parallel()
			var out, diag strings.Builder
			rt, err := php.New(php.Config{Image: image, Stdout: &out, Stderr: &diag})
			if err != nil {
				t.Fatal(err)
			}
			defer rt.Close()
			if err := rt.RunFile(t.Context(), "main.php", nil); err != nil || out.String() != "original" || diag.Len() != 0 {
				t.Error(err, out.String(), diag.String())
			}
		})
	}
}

func TestTemporaryFile(t *testing.T) {
	ctx := t.Context()
	for _, cfg := range []php.Config{{Root: t.TempDir()}, {FS: fstest.MapFS{}}} {
		rt, err := php.New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		r, err := rt.Eval(ctx, `
 mkdir('/cache');
 $a=tempnam('/cache','view');
 $b=tempnam('/cache','view');
 if ($a===$b || dirname($a)!=='/cache' || dirname($b)!=='/cache') throw new Exception('bad temporary path');
 file_put_contents($a, 'compiled');
 rename($a, '/cache/view.php');
 echo file_get_contents('/cache/view.php');
 unlink($b);`)
		if err != nil || r.Error != nil || r.Stdout != "compiled" || r.Stderr != "" {
			t.Fatalf("%+v %v", r, err)
		}
	}
}

func TestCLIStandardStreams(t *testing.T) {
	ctx := t.Context()
	var output strings.Builder
	rt, err := php.New(php.Config{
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
	defer rt.Close()
	if err := rt.RunFile(ctx, "bin/tool", nil); err != nil || output.String() != "hellodone" {
		t.Fatal(err, output.String())
	}
}

func TestRunFilePHPError(t *testing.T) {
	var diagnostics strings.Builder
	p, err := php.New(php.Config{FS: fstest.MapFS{"bad.php": {Data: []byte(`<?php throw new Exception('broken script');`)}}, Stderr: &diagnostics})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	var guest *php.PHPError
	err = p.RunFile(t.Context(), "bad.php", nil)
	if !errors.As(err, &guest) || !strings.Contains(guest.Message, "broken script") || !strings.Contains(diagnostics.String(), "broken script") {
		t.Fatal(err, diagnostics.String())
	}
}
