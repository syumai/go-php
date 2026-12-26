package app

import (
	"flag"
	"log"
	"net/http"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func (s *Spec) HTTPFlags(f *flag.FlagSet) {
	if s.Addr == "" {
		s.Addr = "localhost:8080"
	}
	f.BoolVar(&s.ReadOnly, "readonly", s.ReadOnly, "snapshot the application once and reject writes")
	f.StringVar(&s.Addr, "addr", s.Addr, "HTTP listen address")
}

func (s Spec) serve(rt *php.Runtime) error {
	server := http.Server{Addr: s.Addr, Handler: phphttp.Handler(rt, s.Entry), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("serving /%s on %s", s.Entry, s.Addr)
	return server.ListenAndServe()
}
