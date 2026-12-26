// Package php runs PHP documents using a wasm2go translation of PHP 8.6.
package php

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/syumai/go-php/internal"
)

// Runtime controls the lifetime of independent PHP requests.
// Run and Close may be called concurrently.
type Runtime struct {
	opts     internal.RequestOptions
	lifetime context.Context
	close    context.CancelFunc
	mu       sync.RWMutex
	funcs    map[string]GoFunc
}

// Result reports the SAPI status, not a shell exit code.
type Result struct {
	Stdout, Stderr string
	Status         int32
}

// ErrOutputLimit signals more than 8 MiB of combined stdout and stderr.
var ErrOutputLimit = errors.New("PHP output limit exceeded")

// New creates a runtime without requiring an installed PHP or Wasm runtime.
func New(ctx context.Context) (*Runtime, error) {
	return NewWithConfig(ctx, Config{})
}

// Config exposes only explicitly supplied resources to PHP. Set at most one
// of Root (writable host directory), FS (copied per request) or Image (shared read-only).
// Env contains KEY=value strings. Streams serve raw WASI file descriptors.
// Synchronize shared streams when running concurrent requests.
type Config struct {
	Image          *Image
	Root           string
	FS             fs.FS
	Env            []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// NewWithConfig creates a runtime with an application mounted at /.
func NewWithConfig(ctx context.Context, c Config) (*Runtime, error) {
	if (c.Root != "" && c.FS != nil) || (c.Image != nil && (c.Root != "" || c.FS != nil)) {
		return nil, errors.New("set only one of Root, FS or Image")
	}
	c.Env = slices.Clone(c.Env)

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lifetime, cancel := context.WithCancel(context.Background())
	return &Runtime{opts: internal.RequestOptions(c), lifetime: lifetime, close: cancel}, nil
}

// Close cancels active requests and prevents new requests.
func (r *Runtime) Close(context.Context) error { r.close(); return nil }

// Run executes a PHP document including its opening tags.
// PHP diagnostics are reported in Result. Use a context deadline to bound execution.
func (r *Runtime) Run(ctx context.Context, source string) (Result, error) {
	return r.runBound(ctx, source)
}

// RunWithHost makes go_call(string $request): string available to PHP.
// The callback runs synchronously and must respect context cancellation.
// A callback error fails the request. This low-level API ignores named bindings.
func (r *Runtime) RunWithHost(ctx context.Context, source string, call func(context.Context, string) (string, error)) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := r.lifetime.Err(); err != nil {
		return Result{}, err
	}
	if strings.ContainsRune(source, 0) {
		return Result{}, errors.New("NUL in PHP source")
	}
	if len(source) > 16<<20 {
		return Result{}, errors.New("PHP source exceeds 16 MiB")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(r.lifetime, cancel)
	defer stop()
	if call != nil {
		source = `<?php function go_call(string $request): string {
    if (file_put_contents('/go-request', $request) !== strlen($request)) throw new Exception("host write failed");
    $value = file_get_contents('/go-response');
    if ($value === false) throw new Exception("host read failed");
    return $value;
} ?>` + source
	}
	data, err := internal.Run(ctx, r.opts, source, call)
	if err != nil {
		return Result{}, err
	}
	if len(data) < 8 {
		return Result{}, errors.New("missing PHP result header")
	}
	header := []byte(data[:8])
	status := binary.LittleEndian.Uint32(header)
	n := binary.LittleEndian.Uint32(header[4:])
	if uint64(n) > uint64(len(data)-8) {
		return Result{}, errors.New("invalid PHP output length")
	}
	result := Result{data[8 : 8+n], data[8+n:], int32(status)}
	if status == 3 {
		return result, ErrOutputLimit
	}
	return result, nil
}
