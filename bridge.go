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
// Callbacks must not call Call, Eval, RunFile or Close on the same interpreter.
type GoFunc func(context.Context, []Value) (Value, error)

// Bind exposes fn as a global PHP function in subsequent evaluations.
// Use a unique ASCII identifier that does not collide with PHP builtins or keywords.
func (r *PHP) Bind(name string, fn GoFunc) error {
	if fn == nil || name == "" || strings.EqualFold(name, "go_call") {
		return errors.New("php: invalid function binding")
	}
	for i, c := range name {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9') {
			return fmt.Errorf("php: invalid function name %q", name)
		}
	}
	r.bindingsMu.Lock()
	defer r.bindingsMu.Unlock()
	if err := r.lifetime.Err(); err != nil {
		return ErrClosed
	}
	r.bindings[strings.ToLower(name)] = fn
	r.bindingsChanged = true
	return nil
}

// Snapshot callbacks before entering PHP. A callback can replace a binding
// for the next evaluation without changing the current call.
func (r *PHP) bindingsForEval() string {
	r.bindingsMu.Lock()
	defer r.bindingsMu.Unlock()
	if !r.bindingsChanged {
		return ""
	}
	var prelude strings.Builder
	if len(r.active) == 0 {
		prelude.WriteString(`function go_call(string $request): string {
    if (file_put_contents('/go-request', $request) !== strlen($request)) throw new Exception("host write failed");
    $value = file_get_contents('/go-response');
    if ($value === false) throw new Exception("host read failed");
    return $value;
}`)
	}
	for _, name := range slices.Sorted(maps.Keys(r.bindings)) {
		if r.active[name] != nil {
			continue
		}
		fmt.Fprintf(&prelude, `function %s(...$args) {
 $reply=json_decode(go_call(json_encode(['%s',array_values($args)],JSON_THROW_ON_ERROR)),false,512,JSON_THROW_ON_ERROR);
 if (isset($reply->error)) throw new RuntimeException($reply->error);
 return $reply->value;
}
`, name, name)
	}
	if len(r.active) == 0 {
		prelude.WriteString(extensionPrelude)
		if r.extensions != nil {
			prelude.WriteString(r.extensions.Prelude())
		}
	}
	r.active = maps.Clone(r.bindings)
	r.bindingsChanged = false
	return prelude.String()
}

func dispatch(ctx context.Context, funcs map[string]GoFunc, input []byte) (reply []byte) {
	defer func() {
		if recover() != nil {
			reply = []byte(`{"error":"Go callback panicked"}`)
		}
	}()
	var call []json.RawMessage
	var name string
	var args []json.RawMessage
	if json.Unmarshal(input, &call) != nil || len(call) != 2 || json.Unmarshal(call[0], &name) != nil || funcs[name] == nil || json.Unmarshal(call[1], &args) != nil {
		return []byte(`{"error":"invalid Go call"}`)
	}
	values := make([]Value, len(args))
	for i, arg := range args {
		values[i] = ValueOf(arg)
	}
	result, err := funcs[name](ctx, values)
	if err != nil {
		msg, _ := json.Marshal(err.Error())
		return append(append([]byte(`{"error":`), msg...), '}')
	}
	data, err := json.Marshal(struct {
		Value any `json:"value"`
	}{result.data})
	if err != nil {
		return []byte(`{"error":"invalid Go return value"}`)
	}
	return data
}
