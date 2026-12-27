package internal

import (
	"context"
	"errors"
	"fmt"

	"github.com/syumai/go-php/internal/internal/wasm2go"
	"github.com/syumai/go-php/internal/internal/wasm2go/base"
)

// Reactor owns one PHP request. The caller serializes access and releases
// the instance after a trap, cancellation, terminal result or normal close.
type Reactor struct {
	module *Module
	wasi   *base.WasiStubs
	files  base.FS
	host   *hostFS
	handle uint64
}

func (r *Reactor) Release() {
	if r.module != nil {
		wasm2go.ReleaseMemory(r.module.g)
	}
	if r.wasi != nil {
		r.wasi.CloseAll()
	}
	if r.files != nil {
		r.files.Close()
	}
	*r = Reactor{}
}

func (r *Reactor) guarded(ctx context.Context, fn func() (string, error)) (result string, err error) {
	if err = ctx.Err(); err != nil {
		return "", err
	}
	defer func() {
		if trap := recover(); trap != nil {
			err = fmt.Errorf("PHP guest trap: %v", trap)
		}
		if r.host != nil && r.host.err != nil {
			err = r.host.err
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	}()
	if r.host != nil {
		r.host.ctx = ctx
		defer func() { r.host.ctx = nil }()
	}
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { r.module.g.Interrupt(); close(done) })
	defer func() {
		if !stop() {
			<-done
		}
	}()
	return fn()
}

func (r *Reactor) Open(ctx context.Context, opts RequestOptions, call func(context.Context, string) (string, error)) (err error) {
	defer func() {
		if trap := recover(); trap != nil {
			err = fmt.Errorf("PHP initialization trap: %v", trap)
		}
		if err != nil {
			r.Release()
		}
	}()
	cfg := base.WASIConfig{Env: opts.Env, Stdin: opts.Stdin, Stdout: opts.Stdout, Stderr: opts.Stderr}
	if opts.Image != nil || opts.FS != nil || opts.Root != "" || call != nil {
		r.files, err = opts.mount(ctx)
		if err != nil {
			return err
		}
		cfg.FS = r.files
	}
	if call != nil {
		r.host = &hostFS{FS: r.files, transport: base.NewMemFS(), ctx: ctx, call: call}
		cfg.FS = r.host
	}
	r.wasi = base.NewWASI(cfg)
	r.module = &Module{g: wasm2go.NewWithWASI(r.wasi)}
	wasm2go.SetMaxMemory(r.module.g, 256<<20)
	_, err = r.guarded(ctx, func() (string, error) {
		wasm2go.Initialize(r.module.g)
		_ = wasm2go.WasmInit(r.module.g)
		resp, err := r.module.invoke(0, 2, nil, wasm2go.Inv_0_2)
		if err != nil {
			return "", err
		}
		if err := pbExtractError(resp); err != nil {
			return "", err
		}
		r.handle = readScalarAtField(resp, 1, (*pbReader).readUint64)
		if r.handle == 0 {
			return "", errors.New("PHP request startup failed")
		}
		return "", nil
	})
	return err
}

func (r *Reactor) Eval(ctx context.Context, source string) (string, error) {
	return r.guarded(ctx, func() (string, error) {
		// Encode directly into field 2 to avoid copying large documents twice.
		size := uint64(len(source))
		req := make([]byte, 0, 12+pbVarintLen(size)+int(size))
		req = pbAppendUint64(req, 1, r.handle)
		req = pbAppendTag(req, 2, 2)
		req = pbAppendVarint(req, size)
		req = append(req, source...)
		return frame(r.module.invoke(0, 1, req, wasm2go.Inv_0_1))
	})
}

func (r *Reactor) Shutdown(ctx context.Context) (string, error) {
	return r.guarded(ctx, func() (string, error) {
		return frame(r.module.invoke(0, 0, pbAppendUint64(nil, 1, r.handle), wasm2go.Inv_0_0))
	})
}

func frame(resp []byte, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if err := pbExtractError(resp); err != nil {
		return "", err
	}
	return readScalarAtField(resp, 1, (*pbReader).readString), nil
}
