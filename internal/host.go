package internal

import (
	"context"
	"io"
	"os"

	"github.com/syumai/go-php/internal/internal/wasm2go/base"
)

// hostFS is private to one PHP request. Opening the response synchronously
// dispatches the last binary request without exposing any host paths.
type hostFS struct {
	base.FS
	transport *base.MemFS
	ctx       context.Context
	call      func(context.Context, string) (string, error)
	err       error
}

func (h *hostFS) OpenFile(name string, flag int, perm os.FileMode) (base.File, error) {
	if name != "go-request" && name != "go-response" {
		return h.FS.OpenFile(name, flag, perm)
	}
	if name == "go-response" {
		if flag&(os.O_WRONLY|os.O_RDWR) != 0 {
			return nil, os.ErrPermission
		}
		if h.err != nil {
			return nil, h.err
		}
		h.err = h.dispatch()
		if h.err != nil {
			return nil, h.err
		}
	}
	return h.transport.OpenFile(name, flag, perm)
}

func (h *hostFS) dispatch() error {
	f, err := h.transport.OpenFile("go-request", os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := h.ctx.Err(); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if err != nil {
		return err
	}
	if len(data) > 16<<20 {
		return os.ErrInvalid
	}
	reply, err := h.call(h.ctx, string(data))
	if err != nil {
		return err
	}
	return h.transport.WriteFile("go-response", []byte(reply), 0600)
}
