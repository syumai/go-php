package php

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Value is a JSON-compatible value passed by copy. Its zero value is PHP null.
type Value struct{ data any }

// ValueOf wraps a JSON-encodable Go value for return to PHP.
func ValueOf(v any) Value { return Value{v} }

// As decodes a PHP argument into a Go scalar, slice, map or struct.
func As[T any](v Value) (T, error) {
	var dst T
	raw, ok := v.data.(json.RawMessage)
	if !ok {
		data, err := json.Marshal(v.data)
		if err != nil {
			return dst, err
		}
		raw = data
	}
	err := json.Unmarshal(raw, &dst)
	return dst, err
}

// GoFunc implements a PHP function. Errors become catchable PHP exceptions.
// Concurrent Run calls may invoke the same function concurrently.
type GoFunc func(context.Context, []Value) (Value, error)

// Bind exposes fn as a global PHP function in subsequent Run calls.
// Use a unique ASCII identifier that does not collide with PHP builtins or keywords.
func (r *Runtime) Bind(name string, fn GoFunc) error {
	if fn == nil || name == "" || strings.EqualFold(name, "go_call") {
		return errors.New("php: invalid function binding")
	}
	for i, c := range name {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9') {
			return fmt.Errorf("php: invalid function name %q", name)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.lifetime.Err(); err != nil {
		return err
	}
	if r.funcs == nil {
		r.funcs = make(map[string]GoFunc)
	}
	r.funcs[strings.ToLower(name)] = fn
	return nil
}

// Prepend registers a PHP document to execute before subsequent Run and
// RunFile calls, in registration order. Close the PHP tag before returning
// to the next document. RunWithHost and sessions bypass this prelude.
func (r *Runtime) Prepend(document string) error {
	if err := checkSource(document); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.lifetime.Err(); err != nil {
		return err
	}
	r.prepend += document
	return nil
}

func (r *Runtime) runBound(ctx context.Context, source string) (Result, error) {
	r.mu.RLock()
	funcs := maps.Clone(r.funcs)
	source = r.prepend + source
	r.mu.RUnlock()
	if len(funcs) == 0 {
		return r.RunWithHost(ctx, source, nil)
	}
	var prelude strings.Builder
	prelude.WriteString("<?php ")
	for _, name := range slices.Sorted(maps.Keys(funcs)) {
		fmt.Fprintf(&prelude, `function %s(...$args) {
 $reply=json_decode(go_call(json_encode(['%s',array_values($args)],JSON_THROW_ON_ERROR)),false,512,JSON_THROW_ON_ERROR);
 if (isset($reply->error)) throw new RuntimeException($reply->error);
 return $reply->value;
}
`, name, name)
	}
	prelude.WriteString("?>")
	return r.RunWithHost(ctx, prelude.String()+source, func(ctx context.Context, input string) (string, error) {
		return dispatch(ctx, funcs, input), nil
	})
}

func dispatch(ctx context.Context, funcs map[string]GoFunc, input string) (reply string) {
	defer func() {
		if recover() != nil {
			reply = `{"error":"Go callback panicked"}`
		}
	}()
	var call []json.RawMessage
	var name string
	var args []json.RawMessage
	if json.Unmarshal([]byte(input), &call) != nil || len(call) != 2 || json.Unmarshal(call[0], &name) != nil || funcs[name] == nil || json.Unmarshal(call[1], &args) != nil {
		return `{"error":"invalid Go call"}`
	}
	values := make([]Value, len(args))
	for i, arg := range args {
		values[i] = ValueOf(arg)
	}
	result, err := funcs[name](ctx, values)
	if err != nil {
		msg, _ := json.Marshal(err.Error())
		return `{"error":` + string(msg) + "}"
	}
	data, err := json.Marshal(result.data)
	if err != nil {
		return `{"error":"invalid Go return value"}`
	}
	return `{"value":` + string(data) + "}"
}
