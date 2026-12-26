package php

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/syumai/go-php/internal"
)

// ErrSessionClosed indicates an evaluation after shutdown or a terminal error.
var ErrSessionClosed = errors.New("PHP session is closed")

// Session runs snippets in one PHP request. Calls are serialized. Use a
// deadline on Eval to interrupt long-running code. Always call Close.
type Session struct {
	mu      sync.Mutex
	reactor internal.Reactor
	closed  bool
}

// NewSession starts a PHP request with its own globals and mounted files.
func NewSession(ctx context.Context, c Config) (*Session, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	s := new(Session)
	if err := s.reactor.Open(ctx, internal.RequestOptions(c), nil); err != nil {
		return nil, err
	}
	return s, nil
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

// Eval evaluates PHP without opening tags. Syntax errors return status 2
// and leave the session usable. Exit, fatal errors, overflow and interrupted
// calls end the session. Each result contains only this evaluation's output.
func (s *Session) Eval(ctx context.Context, source string) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Result{}, ErrSessionClosed
	}
	if err := checkSource(source); err != nil {
		return Result{}, err
	}
	return s.eval(ctx, "", source)
}

func (s *Session) eval(ctx context.Context, prefix, source string) (Result, error) {
	result, err := decodeResult(s.reactor.Eval(ctx, prefix, source))
	if err != nil || result.Status != 0 && result.Status != 2 {
		s.closed = true
		s.reactor.Release()
	}
	return result, err
}

// Close runs shutdown functions and returns their output. Repeated calls
// return an empty result. A canceled context discards the instance.
func (s *Session) Close(ctx context.Context) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Result{}, nil
	}
	s.closed = true
	defer s.reactor.Release()
	return decodeResult(s.reactor.Shutdown(ctx))
}
