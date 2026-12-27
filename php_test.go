package php_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	php "github.com/syumai/go-php"
)

func TestDocuments(t *testing.T) {
	ctx := context.Background()
	document := func(ctx context.Context, src string) (php.Result, error) {
		r, err := php.New(php.Config{})
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		return r.Eval(ctx, "?>"+src)
	}
	for _, tc := range []struct{ source, want, diagnostic string }{
		{"Result ✓ <?= 6*7 ?>", "Result ✓ 42", ""},
		{"<?php echo PHP_VERSION;", "8.6.1", ""},
		{`<?php $twice = str_repeat(?, 2); echo $twice("go");`, "gogo", ""},
		{"<?php echo ;", "", "Parse error"},
		{"<?php throw new Exception('oops');", "", "oops"},
		{"<?php echo strlen(random_bytes(32));", "32", ""},
		{"<?php echo file_exists('/etc/passwd')?'bad':'ok';", "ok", ""},
		{"<?php echo json_encode([1,2]), \"\\0\";", "[1,2]\x00", ""},
		{"<?php $x = 1;", "", ""},
		{`<?php declare(strict_types=1); echo array_sum(array_map(fn($n) => $n**2, [1,2,3]));`, "14", ""},
		{`<?php echo (new DateTimeImmutable("2025-01-02"))->format("Ymd");`, "20250102", ""},
		{`<?php echo preg_replace('/[0-9]+/', 'x', 'a12b');`, "axb", ""},
		{`<?php echo getenv('HOME')===false ? 'private' : 'leak';`, "private", ""},
		{`<?php (new Fiber(fn()=>null))->start();`, "", "Fibers are not supported"},
		{"<?php echo $x ?? 'fresh';", "fresh", ""},
	} {
		v, e := document(ctx, tc.source)
		if e != nil || (tc.diagnostic == "" && (v.Stdout != tc.want || v.Error != nil || v.Stderr != "")) || (tc.diagnostic != "" && (v.Error == nil || !strings.Contains(v.Stderr, tc.diagnostic))) {
			t.Errorf("%s: %+v %v", tc.source, v, e)
		}
	}
	if _, e := document(ctx, "<?php echo str_repeat('a',9000000);"); !errors.Is(e, php.ErrOutputLimit) {
		t.Errorf("output: %v", e)
	}
	timeout, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if _, e := document(timeout, "<?php while(true){}"); !errors.Is(e, context.DeadlineExceeded) {
		t.Errorf("timeout: %v", e)
	}
	if v, e := document(ctx, "<?= 42 ?>"); e != nil || v.Stdout != "42" {
		t.Errorf("recovery: %+v %v", v, e)
	}
}

func TestConcurrent(t *testing.T) {
	ctx := context.Background()
	r, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res, err := r.Eval(ctx, "echo '"+name+"';")
			if err != nil || res.Stdout != name {
				t.Errorf("%+v %v", res, err)
			}
		})
	}
}

func TestClose(t *testing.T) {
	ctx := context.Background()
	r, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Eval(ctx, "a\x00b"); err == nil {
		t.Fatal("accepted NUL in source")
	}
	done := make(chan error, 1)
	go func() {
		_, err := r.Eval(ctx, "while (true) {}")
		done <- err
	}()
	time.Sleep(20 * time.Millisecond)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("running request: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not cancel execution")
	}
	if _, err := r.Eval(ctx, "echo 42;"); !errors.Is(err, php.ErrClosed) {
		t.Errorf("closed runtime: %v", err)
	}
}
