package php_test

import (
	"context"
	"errors"

	"testing"

	php "github.com/syumai/go-php"
)

func TestBind(t *testing.T) {
	ctx := t.Context()
	rt, _ := php.New(php.Config{})
	defer rt.Close()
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
	r, err := rt.Eval(ctx, `echo Go_Inc(41)->n; try{go_inc();}catch(RuntimeException $e){echo $e->getMessage();} try{go_panic();}catch(RuntimeException $e){echo $e->getMessage();}`)
	if err != nil || r.Stdout != "42missing argumentGo callback panicked" {
		t.Fatal(r, err)
	}
}

func TestBindingSnapshot(t *testing.T) {
	rt, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	next := func(context.Context, []php.Value) (php.Value, error) { return php.ValueOf("B"), nil }
	if err := rt.Bind("letter_go", func(context.Context, []php.Value) (php.Value, error) {
		return php.ValueOf("A"), rt.Bind("LETTER_GO", next)
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"AA", "BB"} {
		r, err := rt.Eval(t.Context(), `echo letter_go(),letter_go();`)
		if err != nil || r.Stdout != want {
			t.Fatal(r, err)
		}
	}
}

func TestBindingUsesCurrentEvalContext(t *testing.T) {
	p, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	type key struct{}
	if _, err := p.Eval(t.Context(), "$prefix='bound:';"); err != nil {
		t.Fatal(err)
	}
	if err := p.Bind("go_context", func(ctx context.Context, _ []php.Value) (php.Value, error) {
		return php.ValueOf(ctx.Value(key{})), ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"one", "two"} {
		ctx, cancel := context.WithCancel(context.WithValue(t.Context(), key{}, want))
		result, err := p.Eval(ctx, "echo $prefix,go_context();")
		cancel()
		if err != nil || result.Error != nil || result.Stdout != "bound:"+want {
			t.Fatal(result, err)
		}
	}
}
