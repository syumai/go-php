package internal

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/syumai/phpwasm2go"
	"github.com/syumai/phpwasm2go/base"
)

// Reactor owns one PHP request. The caller serializes access and releases
// the instance after a trap, cancellation, terminal result or normal close.
type Reactor struct {
	mapping mapping
	module  *Module
	wasi    *base.WasiStubs
	files   base.FS
	host    *hostFS
	handle  uint64
}

func (r *Reactor) Release() {
	if r.module != nil {
		if r.mapping.memory != nil {
			r.mapping.cleanup.Stop()
		}
		wasm2go.ReleaseMemory(r.module.g)
	}
	if r.mapping.memory != nil {
		unmap(r.mapping.memory)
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

func (r *Reactor) Open(ctx context.Context, opts RequestOptions, call func(context.Context, []byte) []byte) (err error) {
	defer func() {
		if trap := recover(); trap != nil {
			err = fmt.Errorf("PHP initialization trap: %v", trap)
		}
		if err != nil {
			r.Release()
		}
	}()
	limit, err := MemoryLimit(opts.MaxMemory)
	if err != nil {
		return err
	}
	cfg := base.WASIConfig{Env: opts.Env, Stdin: opts.Stdin, Stdout: opts.Stdout, Stderr: opts.Stderr}
	if opts.Image != nil || opts.FS != nil || opts.Root != "" || call != nil {
		r.files, err = opts.mount(ctx)
		if err != nil {
			return err
		}
		r.files, cfg.Env, err = withTempDir(r.files, cfg.Env)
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
	r.module = &Module{g: processData.newModule(r.wasi, &r.mapping, limit)}
	wasm2go.SetMaxMemory(r.module.g, uint64(limit))
	if opts.Native != nil {
		sdk, ok := any(r.module.g).(interface {
			SetNativeHandler(func([]byte, uint32) int32)
		})
		if !ok {
			return errors.New("extensions require the SDK v3 runtime")
		}
		sdk.SetNativeHandler(opts.Native)
	}
	_, err = r.guarded(ctx, func() (string, error) {
		wasm2go.Initialize(r.module.g)
		_ = wasm2go.WasmInit(r.module.g)
		var input []byte
		if len(opts.Uploads) > 0 {
			var payload []byte
			for _, body := range opts.Uploads {
				payload = base64.StdEncoding.AppendEncode(payload, body)
				payload = append(payload, ',')
			}
			input = pbAppendBytes(nil, 1, payload)
		}
		resp, err := r.module.invoke(0, 2, input, wasm2go.Inv_0_2)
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
		// The reactor owns this module exclusively. Write the protobuf header
		// and source into one guest allocation, avoiding a Go source buffer.
		var prefix [22]byte // two tags and two uint64 varints
		header := pbAppendUint64(prefix[:0], 1, r.handle)
		header = pbAppendTag(header, 2, 2)
		header = pbAppendVarint(header, uint64(len(source)))
		n := len(header) + len(source)
		g := r.module.g
		ptr := wasm2go.WasmAlloc(g, wptr(n))
		if ptr == 0 {
			return "", errors.New("PHP request allocation failed")
		}
		defer wasm2go.WasmFree(g, ptr)
		start := wptrOff(ptr)
		dst := wasm2go.Memory(g)[start : start+uint64(n)]
		copy(dst, header)
		copy(dst[len(header):], source)
		packed, err := wasm2go.Inv_0_1(g, ptr, wptr(n))
		if err != nil {
			return "", err
		}
		off, size := decodeResult(g, packed)
		if size == 0 {
			return "", errors.New("missing PHP response")
		}
		defer wasm2go.WasmFree(g, wptr(off))
		// The call may have grown memory. readString copies the response
		// before the deferred WasmFree, so no guest bytes escape.
		return frame(wasm2go.Memory(g)[off:off+size], nil)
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
