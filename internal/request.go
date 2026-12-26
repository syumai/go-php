package internal

import (
	"context"
	"fmt"

	"github.com/syumai/go-php/internal/internal/wasm2go"
	"github.com/syumai/go-php/internal/internal/wasm2go/base"
)

// Run uses the generated service transport on a request-local Module.
// The generated package-level PhpRun uses a shared interpreter and host WASI.
func Run(ctx context.Context, opts RequestOptions, source string, call func(context.Context, string) (string, error)) (result string, err error) {
	defer func() {
		if trap := recover(); trap != nil {
			err = fmt.Errorf("PHP guest trap: %v", trap)
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	}()
	cfg := base.WASIConfig{Env: opts.Env, Stdin: opts.Stdin, Stdout: opts.Stdout, Stderr: opts.Stderr}
	if opts.Image != nil || opts.FS != nil || opts.Root != "" || call != nil {
		cfg.FS, err = opts.mount(ctx)
		if err != nil {
			return "", err
		}
		defer cfg.FS.Close()
	}
	if call != nil {
		host := &hostFS{FS: cfg.FS, transport: base.NewMemFS(), ctx: ctx, call: call}
		cfg.FS = host
		defer func() {
			if host.err != nil {
				err = host.err
			}
		}()
	}
	wasi := base.NewWASI(cfg)
	defer wasi.CloseAll()
	m := &Module{g: wasm2go.NewWithWASI(wasi)}
	defer wasm2go.ReleaseMemory(m.g)
	wasm2go.SetMaxMemory(m.g, 256<<20)
	stop := context.AfterFunc(ctx, m.g.Interrupt)
	defer stop()
	wasm2go.Initialize(m.g)
	_ = wasm2go.WasmInit(m.g)
	// Encode the PHP closing tag and document directly into field 1.
	// Concatenating them first would copy the entire source twice.
	const prefix = "?>"
	size := uint64(len(prefix) + len(source))
	req := make([]byte, 0, 1+pbVarintLen(size)+int(size))
	req = pbAppendTag(req, 1, 2)
	req = pbAppendVarint(req, size)
	req = append(req, prefix...)
	req = append(req, source...)
	resp, err := m.invoke(0, 0, req, wasm2go.Inv_0_0)
	if err != nil {
		return "", err
	}
	if err = pbExtractError(resp); err != nil {
		return "", err
	}
	return readScalarAtField(resp, 1, (*pbReader).readString), nil
}
