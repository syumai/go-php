package php

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestCall(t *testing.T) {
	var out bytes.Buffer
	p, err := New(Config{Stdout: &out})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ctx := t.Context()
	if err := p.Bind("go_double", func(ctx context.Context, args []Value) (Value, error) {
		n, err := As[int](args[0])
		return ValueOf(n * 2), err
	}); err != nil {
		t.Fatal(err)
	}
	if r, err := p.Eval(ctx, `class Calc { static function add($x) {echo "debug";return [go_double($x), null];} }`); err != nil || r.Error != nil {
		t.Fatal(r, err)
	}
	v, err := p.Call(ctx, "Calc::add", ValueOf(21))
	if err != nil {
		t.Fatal(err)
	}
	got, err := As[[]*int](v)
	if err != nil || len(got) != 2 || got[0] == nil || *got[0] != 42 || got[1] != nil || out.String() != "debug" {
		t.Fatal(got, err, out.String())
	}
	var guest *PHPError
	if _, err := p.Call(ctx, "missing');exit(4);//"); !errors.As(err, &guest) {
		t.Fatal(err)
	}
	v, err = p.Call(ctx, "strlen", ValueOf("a\x00b"))
	n, decodeErr := As[int](v)
	if err != nil || decodeErr != nil || n != 3 {
		t.Fatal(n, err, decodeErr)
	}
}
