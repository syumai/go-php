package app

import (
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

// A request holds its handler until completion. A failed replacement never
// changes the live pointer. Syntax validation does not execute application code.
func (s Spec) replacement(ctx context.Context, root string, c php.Config, opts phphttp.Options) (http.Handler, error) {
	image, err := php.PrepareFS(ctx, os.DirFS(root))
	if err != nil {
		return nil, err
	}
	c.Image = image
	p, err := php.New(c)
	if err != nil {
		return nil, err
	}
	entry := base64.StdEncoding.EncodeToString([]byte("/" + s.Entry))
	r, err := p.Eval(ctx, "$src=file_get_contents(base64_decode('"+entry+"')); if($src===false)throw new Exception('missing entry'); token_get_all($src,TOKEN_PARSE);")
	closeErr := p.Close()
	if err != nil {
		return nil, err
	}
	if r.Error != nil {
		return nil, r.Error
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return opts.Handler(c, s.Entry), nil
}
func (s Spec) reloadable(root string, c php.Config, opts phphttp.Options, initial http.Handler) (http.Handler, func()) {
	var live atomic.Pointer[http.Handler]
	live.Store(&initial)
	c.Image = nil
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-signals:
				check, stop := context.WithTimeout(ctx, 30*time.Second)
				next, err := s.replacement(check, root, c, opts)
				stop()
				if err != nil {
					log.Printf("keeping previous application: %v", err)
					continue
				}
				live.Store(&next)
				log.Printf("reloaded /%s", s.Entry)
			}
		}
	}()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { (*live.Load()).ServeHTTP(w, r) }), func() { signal.Stop(signals); cancel() }
}
