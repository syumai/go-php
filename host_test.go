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

func TestBind(t *testing.T) {
	ctx := t.Context()
	rt, _ := php.New(ctx)
	defer rt.Close(ctx)
	fn := func(ctx context.Context, args []php.Value) (php.Value, error) {
		if len(args) == 0 {
			return php.Value{}, errors.New("missing argument")
		}
		n, err := php.As[int64](args[0])
		return php.ValueOf(map[string]int64{"n": n + 1}), err
	}
	for _, name := range []string{"", "go_call", "a);", "1bad"} {
		if rt.Bind(name, fn) == nil {
			t.Fatal(name)
		}
	}
	if err := rt.Bind("go_inc", fn); err != nil {
		t.Fatal(err)
	}
	if err := rt.Bind("go_panic", func(context.Context, []php.Value) (php.Value, error) { panic("secret") }); err != nil {
		t.Fatal(err)
	}
	r, err := rt.Run(ctx, `<?php echo Go_Inc(41)->n; try{go_inc();}catch(RuntimeException $e){echo $e->getMessage();} try{go_panic();}catch(RuntimeException $e){echo $e->getMessage();}`)
	if err != nil || r.Stdout != "42missing argumentGo callback panicked" {
		t.Fatal(r, err)
	}
}

func TestBindingSnapshot(t *testing.T) {
	rt, err := php.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(t.Context())
	next := func(context.Context, []php.Value) (php.Value, error) { return php.ValueOf("B"), nil }
	if err := rt.Bind("letter_go", func(context.Context, []php.Value) (php.Value, error) {
		return php.ValueOf("A"), rt.Bind("LETTER_GO", next)
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"AA", "BB"} {
		r, err := rt.Run(t.Context(), `<?= letter_go(),letter_go() ?>`)
		if err != nil || r.Stdout != want {
			t.Fatal(r, err)
		}
	}
}
