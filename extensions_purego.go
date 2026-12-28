//go:build gphp_purego

package php

import (
	"context"
	_ "embed"
	"errors"

	"github.com/syumai/go-php/internal/purego"
	"github.com/syumai/phpwasm2go"
)

// Require the stripped interpreter at compile time.
const _ = wasm2go.CoreOnly

//go:embed internal/purego/functions.php
var extensionPrelude string

func installExtensions(p *PHP) {
	p.bindings["__gphp_ext"] = func(ctx context.Context, args []Value) (Value, error) {
		if len(args) != 2 {
			return Value{}, errors.New("invalid extension call")
		}
		name, err := As[string](args[0])
		if err != nil {
			return Value{}, err
		}
		a, err := As[[]string](args[1])
		if err != nil {
			return Value{}, err
		}
		v, err := purego.Call(name, a)
		return ValueOf(v), err
	}
	p.bindingsChanged = true
}
