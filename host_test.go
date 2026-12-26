package php_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	php "github.com/syumai/go-php"
)

func TestHost(t *testing.T) {
	ctx := t.Context()
	r, err := php.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close(ctx)
	call := func(_ context.Context, req string) (string, error) { return strings.ToUpper(req), nil }
	res, err := r.RunWithHost(ctx, `<?php echo go_call(str_repeat("x",65536)),go_call("a\0b"),go_call(""),go_call("two");`, call)
	if err != nil || res.Stdout != strings.Repeat("X", 65536)+"A\x00BTWO" || res.Stderr != "" {
		t.Fatalf("output length %d, %s, %v", len(res.Stdout), res.Stderr, err)
	}
	failure := errors.New("callback failure")
	_, err = r.RunWithHost(ctx, `<?= go_call("test") ?>`, func(context.Context, string) (string, error) { return "", failure })
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	res, err = r.Run(ctx, `<?= function_exists("go_call") || file_exists("/go-response") ? "leak" : "ok" ?>`)
	if err != nil || res.Stdout != "ok" {
		t.Fatal(res, err)
	}
}
