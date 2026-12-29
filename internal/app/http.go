package app

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"net/http/fcgi"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func (s *Spec) HTTPFlags(f *flag.FlagSet) {
	addr, help := "localhost:8080", "HTTP listen address"
	if s.FastCGI {
		addr, help = "127.0.0.1:9000", "FastCGI listen address (host:port, unix:/path or stdin)"
	}
	if s.Addr == "" {
		s.Addr = addr
	}
	f.BoolVar(&s.ReadOnly, "readonly", s.ReadOnly, "snapshot the application once and reject writes")
	f.StringVar(&s.Addr, "addr", s.Addr, help)
}

func (s Spec) serve(cfg php.Config) error {
	handler := phphttp.Handler(cfg, s.Entry)
	if s.FastCGI {
		return serveFastCGI(s.Addr, handler)
	}
	server := http.Server{Addr: s.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("serving /%s on %s", s.Entry, s.Addr)
	return server.ListenAndServe()
}

func serveFastCGI(address string, handler http.Handler) error {
	if address == "stdin" {
		return fcgi.Serve(nil, handler)
	}
	network, addr := "tcp", address
	if path, ok := strings.CutPrefix(addr, "unix:"); ok {
		network, addr = "unix", path
	}
	listener, err := net.Listen(network, addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	log.Printf("serving FastCGI on %s", listener.Addr())
	if network != "unix" {
		return fcgi.Serve(listener, handler)
	}
	// Close the listener on termination so Go removes its socket file.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cancel := context.AfterFunc(ctx, func() { listener.Close() })
	defer cancel()
	err = fcgi.Serve(listener, handler)
	if ctx.Err() != nil && errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}
