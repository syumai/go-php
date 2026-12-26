// Package php runs PHP documents using a wasm2go translation of PHP 8.5.
package php

import (
	"context"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/syumai/go-php/internal"
)

// Runtime controls the lifetime of independent PHP requests.
// Run and Close may be called concurrently.
type Runtime struct {
	lifetime context.Context
	close    context.CancelFunc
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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lifetime, cancel := context.WithCancel(context.Background())
	return &Runtime{lifetime, cancel}, nil
}

// Close cancels active requests and prevents new requests.
func (r *Runtime) Close(context.Context) error { r.close(); return nil }

// Run executes a PHP document including its opening tags.
// PHP diagnostics are reported in Result. Use a context deadline to bound execution.
func (r *Runtime) Run(ctx context.Context, source string) (Result, error) {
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
	data, err := internal.Run(ctx, "?>"+source)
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
