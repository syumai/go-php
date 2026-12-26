// Package php runs PHP 8.5 snippets in fresh WebAssembly instances.
package php

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

//go:embed php.wasm
var binary []byte

// Runtime shares compiled code across calls. Run can be called concurrently.
type Runtime struct {
	rt       wazero.Runtime
	compiled wazero.CompiledModule
}

// Result reports the SAPI status, not a shell exit code.
type Result struct {
	Stdout, Stderr string
	Status         int32
}

type request struct {
	out, err bytes.Buffer
	start    time.Time
	jumped   bool
	overflow bool
}
type requestKey struct{}

// New compiles the embedded interpreter. Close it when done.
func New(ctx context.Context) (*Runtime, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithMemoryLimitPages(4096))
	compiled, err := rt.CompileModule(ctx, binary)
	if err != nil {
		rt.Close(ctx)
		return nil, err
	}
	b := rt.NewHostModuleBuilder("a")
	for _, def := range compiled.ImportedFunctions() {
		_, name, _ := def.Import()
		b.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(ctx context.Context, m api.Module, s []uint64) {
			req := ctx.Value(requestKey{}).(*request)
			req.call(ctx, m, name, def, s)
		}), def.ParamTypes(), def.ResultTypes()).Export(name)
	}
	if _, err = b.Instantiate(ctx); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return &Runtime{rt, compiled}, nil
}

// Close releases compiled code and all running instances.
func (r *Runtime) Close(ctx context.Context) error { return r.rt.Close(ctx) }

// Run evaluates a PHP document including opening tags. PHP errors are in Result.
func (r *Runtime) Run(ctx context.Context, source string) (Result, error) {
	if strings.ContainsRune(source, 0) {
		return Result{}, fmt.Errorf("NUL in PHP source")
	}
	req := &request{start: time.Now()}
	ctx = context.WithValue(ctx, requestKey{}, req)
	m, err := r.rt.InstantiateModule(ctx, r.compiled, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return Result{}, err
	}
	defer m.Close(ctx)
	call := func(name string, args ...uint64) uint64 {
		if err != nil {
			return 0
		}
		var v []uint64
		v, err = m.ExportedFunction(name).Call(ctx, args...)
		if len(v) > 0 {
			return v[0]
		}
		return 0
	}
	call("db") // __wasm_call_ctors
	// php_wasm_init
	if call("Hb") != 0 && err == nil {
		return Result{}, fmt.Errorf("PHP startup failed")
	}
	src := "?>" + source + "\x00"
	p := call("ib", uint64(len(src)))
	if err == nil && (p == 0 || !m.Memory().WriteString(uint32(p), src)) {
		return Result{}, fmt.Errorf("source too large")
	}
	call("Bb", p)        // wasm_set_php_code
	status := call("Gb") // wasm_sapi_handle_request
	if req.overflow {
		err = ErrOutputLimit
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return Result{req.out.String(), req.err.String(), int32(status)}, err
}

// ErrOutputLimit signals more than 8 MiB of combined stdout and stderr.
var ErrOutputLimit = errors.New("PHP output limit exceeded")
