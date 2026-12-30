// Package php embeds PHP 8.6 in Go.
package php

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/syumai/go-php/ext"
	"github.com/syumai/go-php/internal"
)

// PHP owns a single interpreter and PHP request. Evaluations are serialized
// and share globals, declarations and mounted files. Use separate instances
// for independent requests. Always call Close.
type PHP struct {
	mu              sync.Mutex
	reactor         internal.Reactor
	extensions      *ext.Set
	lifetime        context.Context
	cancel          context.CancelFunc
	released        bool
	mounted         bool
	stdout, stderr  io.Writer
	bindingsMu      sync.Mutex
	bindingsChanged bool
	bindings        map[string]GoFunc
	active          map[string]GoFunc
	callReply       []byte // only used while Call holds mu
	calling         bool
}

// Result captures the output and PHP-level error of an Eval.
type Result struct {
	Stdout, Stderr string
	Error          *PHPError
}

// PHPError describes a PHP syntax error, fatal error or uncaught exception.
type PHPError struct{ Message string }

func (e *PHPError) Error() string { return e.Message }

var (
	ErrClosed      = errors.New("PHP interpreter is closed")
	ErrOutputLimit = errors.New("PHP output limit exceeded")
)

type exitError int

func (e exitError) Error() string { return fmt.Sprintf("PHP exited with status %d", int(e)) }

// ExitCode recognizes an explicit PHP exit, including exit(0).
func ExitCode(err error) (int, bool) {
	var exit exitError
	ok := errors.As(err, &exit)
	return int(exit), ok
}

// Config exposes only explicitly supplied resources to PHP. Set at most one
// of Root (writable host directory), FS (copied per instance) or Image (shared read-only).
// Env contains KEY=value strings. Streams serve WASI descriptors, RunFile output and shutdown output.
// Synchronize shared streams when running concurrent requests.
type Config struct {
	// MaxMemory limits guest linear memory in bytes. Zero uses 256 MiB.
	MaxMemory      uint64
	Extensions     []ext.Factory
	Image          *Image
	Root           string
	FS             fs.FS
	Env            []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

func (c Config) validate() error {
	if (c.Root != "" && c.FS != nil) || (c.Image != nil && (c.Root != "" || c.FS != nil)) {
		return errors.New("set only one of Root, FS or Image")
	}
	return nil
}

// New creates an independent PHP interpreter using cfg.
func New(cfg Config) (*PHP, error) {
	return NewWithUploads(cfg, nil)
}

// NewWithUploads starts a request with up to 20 binary upload bodies.
// PHP creates the temporary files and returns their paths or upload error
// codes in $__gphp_paths for the HTTP adapter to consume before user code.
func NewWithUploads(cfg Config, uploads [][]byte) (*PHP, error) {
	if len(uploads) > 20 {
		return nil, errors.New("too many PHP uploads")
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &PHP{
		lifetime: ctx, cancel: cancel,
		stdout: cfg.Stdout, stderr: cfg.Stderr,
		mounted:  cfg.FS != nil || cfg.Root != "" || cfg.Image != nil,
		bindings: make(map[string]GoFunc),
	}
	opts := internal.RequestOptions{Uploads: uploads, MaxMemory: cfg.MaxMemory, Image: cfg.Image, Root: cfg.Root, FS: cfg.FS, Stdin: cfg.Stdin, Stdout: cfg.Stdout, Stderr: cfg.Stderr}
	// Only the builder may select optional modules, never inherited variables.
	opts.Env = make([]string, 0, len(cfg.Env)+2)
	for _, v := range cfg.Env {
		if !strings.HasPrefix(v, "GPHP_SDK_MODULES=") && !strings.HasPrefix(v, "GPHP_BUILTINS=") {
			opts.Env = append(opts.Env, v)
		}
	}
	if len(cfg.Extensions) > 0 {
		set, err := ext.Open(cfg.Extensions)
		if err != nil {
			cancel()
			return nil, err
		}
		p.extensions = set
		opts.Native = set.Invoke
		opts.Env = append(opts.Env, "GPHP_SDK_MODULES="+set.Manifest(), "GPHP_BUILTINS="+set.Builtins())
	}
	if err := p.reactor.Open(ctx, opts, func(ctx context.Context, input []byte) []byte {
		// Bind requests are JSON arrays. Call returns a separate, NUL-prefixed
		// JSON message so PHP output never becomes part of a return value.
		if p.calling && len(input) > 0 && input[0] == 0 {
			p.callReply = input[1:]
			return []byte("ok")
		}
		return dispatch(ctx, p.active, input)
	}); err != nil {
		if p.extensions != nil {
			p.extensions.Close()
		}
		cancel()
		return nil, err
	}
	return p, nil
}

func checkSource(source string) error {
	if strings.ContainsRune(source, 0) {
		return errors.New("NUL in PHP source")
	}
	if len(source) > 16<<20 {
		return errors.New("PHP source exceeds 16 MiB")
	}
	return nil
}

// Eval executes PHP statements without opening tags. PHP syntax errors are
// reported in Result.Error and allow another Eval. Fatal errors, exit and
// interrupted evaluations end the interpreter.
func (p *PHP) Eval(ctx context.Context, source string) (Result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.eval(ctx, source)
}

func (p *PHP) eval(ctx context.Context, source string) (Result, error) {
	if p.lifetime.Err() != nil {
		return Result{}, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := checkSource(source); err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(p.lifetime, cancel)
	defer stop()
	if glue := p.bindingsForEval(); glue != "" {
		r, err := p.evaluate(ctx, glue)
		if err != nil || r.Error != nil {
			if !p.released {
				p.release()
			}
			return r, err
		}
	}
	return p.evaluate(ctx, source)
}

func (p *PHP) evaluate(ctx context.Context, source string) (Result, error) {
	result, status, err := decodeResult(p.reactor.Eval(ctx, source))
	if err != nil || status != 0 && status != 2 {
		p.release()
	}
	return result, err
}

func (p *PHP) release() {
	p.cancel()
	p.bindingsMu.Lock()
	p.bindings = nil
	p.active = nil
	p.bindingsMu.Unlock()
	p.reactor.Release()
	if p.extensions != nil {
		p.extensions.Close()
	}
	p.released = true
}

func (p *PHP) write(r Result) error {
	var errs []error
	for _, stream := range []struct {
		w io.Writer
		s string
	}{{p.stdout, r.Stdout}, {p.stderr, r.Stderr}} {
		if stream.w != nil && stream.s != "" {
			n, err := io.WriteString(stream.w, stream.s)
			if n != len(stream.s) && err == nil {
				err = io.ErrShortWrite
			}
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Close interrupts a running evaluation or finalizes an idle interpreter.
// Shutdown output goes to Config.Stdout and Config.Stderr. Close is idempotent.
func (p *PHP) Close() error {
	p.cancel()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.released {
		return nil
	}
	defer p.release()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	r, _, err := decodeResult(p.reactor.Shutdown(ctx))
	if err == nil && r.Error != nil {
		err = r.Error
	}
	return errors.Join(err, p.write(r))
}

func decodeResult(data string, err error) (Result, uint32, error) {
	if err != nil {
		return Result{}, 0, err
	}
	if len(data) < 8 {
		return Result{}, 0, errors.New("missing PHP result header")
	}
	status := binary.LittleEndian.Uint32([]byte(data[:4]))
	n := binary.LittleEndian.Uint32([]byte(data[4:8]))
	if uint64(n) > uint64(len(data)-8) {
		return Result{}, status, errors.New("invalid PHP output length")
	}
	result := Result{Stdout: data[8 : 8+n], Stderr: data[8+n:]}
	switch {
	case status == 0:
	case status == 2 || status == 4:
		result.Error = &PHPError{Message: strings.TrimSpace(result.Stderr)}
	case status == 3:
		err = ErrOutputLimit
	case status >= 256 && status <= 511:
		err = exitError(status - 256)
	default:
		err = fmt.Errorf("invalid PHP interpreter status %d", status)
	}
	return result, status, err
}
