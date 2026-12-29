package app

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/internal/fpm"
	"github.com/syumai/go-php/phphttp"
)

func (s *Spec) HTTPFlags(f *flag.FlagSet) {
	addr, help := "localhost:8080", "HTTP listen address"
	if s.FastCGI {
		s.Pool.Flags(f)
		f.Func("y", "load a PHP-FPM pool file", func(path string) error { return fpm.ReadPool(f, path) })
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
		return fpm.Worker(handler)
	}
	server := http.Server{Addr: s.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("serving /%s on %s", s.Entry, s.Addr)
	return server.ListenAndServe()
}

func (s Spec) serveFastCGI() error {
	if err := s.Pool.Validate(); err != nil {
		return err
	}
	var listener net.Listener
	var err error
	if s.Addr == "stdin" {
		listener, err = net.FileListener(os.Stdin)
	} else if path, ok := strings.CutPrefix(s.Addr, "unix:"); ok {
		listener, err = net.Listen("unix", path)
	} else {
		listener, err = net.Listen("tcp", s.Addr)
	}
	if err != nil {
		return err
	}
	defer listener.Close()
	log.Printf("serving FastCGI on %s (%s, max children %d)", listener.Addr(), s.Pool.Mode, s.Pool.MaxChildren)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()
	reload := make(chan os.Signal, 1)
	signal.Notify(reload, syscall.SIGUSR2)
	defer signal.Stop(reload)
	return s.Pool.Serve(ctx, listener, reload)
}
