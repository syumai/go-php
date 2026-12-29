package phphttp

import (
	"context"
	"net"
	"net/http/fcgi"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	php "github.com/syumai/go-php"
)

func TestFinishRequest(t *testing.T) {
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte(`<?php
 if (!function_exists('fastcgi_finish_request')) { echo "http"; return; }
 echo 'first';
 ob_start(fn($s) => strtoupper($s));
 echo 'second';
 if (!fastcgi_finish_request() || fastcgi_finish_request()) exit(1);
 wait_for_client();
 echo 'last';
 `)}}}
	release, done := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	opts := Options{Setup: func(p *php.PHP) error {
		return p.Bind("wait_for_client", func(context.Context, []php.Value) (php.Value, error) {
			select {
			case <-release:
				close(done)
			case <-ctx.Done():
			}
			return php.Value{}, nil
		})
	}}
	handler := opts.Handler(cfg, "index.php")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Body.String() != "http" {
		t.Fatal(w.Body.String())
	}
	client, err := exec.LookPath("cgi-fcgi")
	if err != nil {
		t.Skip("requires cgi-fcgi")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go fcgi.Serve(l, handler)
	cmd := exec.CommandContext(ctx, client, "-bind", "-connect", l.Addr().String())
	cmd.Env = []string{"REQUEST_METHOD=GET", "REQUEST_URI=/", "SERVER_PROTOCOL=HTTP/1.1"}
	out, err := cmd.CombinedOutput()
	close(release)
	if err != nil || !strings.HasSuffix(string(out), "\r\n\r\nfirstSECOND") {
		t.Fatalf("%s %v", out, err)
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("PHP did not continue")
	}
}
