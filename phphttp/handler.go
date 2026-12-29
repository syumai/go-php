// Package phphttp serves PHP front controllers through net/http.
package phphttp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/fcgi"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/internal/fpm"
)

// Options configures a PHP front controller.
type Options struct {
	// Workers limits simultaneous PHP interpreters per handler. Nonpositive values disable the limit.
	Workers int
	// Timeout limits each request. Nonpositive values default to 30 seconds.
	Timeout time.Duration
	// DocumentRoot is relative to the mount. It defaults to the entry directory.
	DocumentRoot string
	// Setup can bind request-local Go functions before executing the entry script.
	// The handler owns the interpreter and calls Close after the script returns.
	Setup func(*php.PHP) error
}

// Handler starts an independent interpreter per request, using a trusted
// entry point in the mounted tree. It supports query strings, cookies, URL-encoded forms and raw bodies up to 2 MiB.
// The handler captures output and reserves gphp_response for response metadata.
func Handler(cfg php.Config, entry string) http.Handler {
	return (Options{}).Handler(cfg, entry)
}

// Handler serves entry with these options.
func (o Options) Handler(cfg php.Config, entry string) http.Handler {
	timeout := o.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	var slots, admission chan struct{}
	if o.Workers > 0 {
		slots = make(chan struct{}, o.Workers)
		admission = make(chan struct{}, o.Workers*2)
	}
	script := path.Join("/", entry)
	root := path.Dir(script)
	if o.DocumentRoot != "" {
		root = path.Join("/", o.DocumentRoot)
	}
	name := strings.TrimPrefix(script, strings.TrimSuffix(root, "/"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if admission != nil {
			select {
			case admission <- struct{}{}:
				defer func() { <-admission }()
			default:
				http.Error(w, "PHP queue full", 503)
				return
			}
		}
		env := fpm.Env(w, r)
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			if _, ok := err.(*http.MaxBytesError); ok {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "invalid request body", http.StatusBadRequest)
			}
			return
		}
		// Read the bounded upload before reserving an interpreter. The
		// FastCGI completion goroutine owns its slot until PHP shuts down.
		done := func() {}
		if slots != nil {
			select {
			case slots <- struct{}{}:
			case <-r.Context().Done():
				return
			}
			done = sync.OnceFunc(func() { <-slots })
		}
		async := false
		defer func() {
			if !async {
				done()
			}
		}()
		contentType, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		form := r.Method == http.MethodPost && contentType == "application/x-www-form-urlencoded"
		var fields string
		if r.Method == http.MethodPost && contentType == "multipart/form-data" {
			parts, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(2 << 20)
			if err != nil {
				http.Error(w, "invalid form", 400)
				return
			}
			defer parts.RemoveAll()
			if len(parts.File) > 0 {
				http.Error(w, "file uploads unsupported", 415)
				return
			}
			fields = url.Values(parts.Value).Encode()
		}
		if !strings.HasPrefix(script, strings.TrimSuffix(root, "/")+"/") || name == "" {
			http.Error(w, "entry outside document root", 500)
			return
		}
		scheme, port := "http", "80"
		if r.TLS != nil {
			scheme, port = "https", "443"
		}
		host := r.Host
		if name, p, err := net.SplitHostPort(host); err == nil {
			host, port = name, p
		}
		remote, remotePort, _ := net.SplitHostPort(r.RemoteAddr)
		server := map[string]string{
			"REQUEST_METHOD": r.Method, "REQUEST_URI": r.URL.RequestURI(), "QUERY_STRING": r.URL.RawQuery,
			"HTTP_HOST": r.Host, "SERVER_NAME": host, "SERVER_PORT": port, "REQUEST_SCHEME": scheme,
			"REMOTE_ADDR": remote, "SCRIPT_FILENAME": script, "SCRIPT_NAME": name, "PHP_SELF": name,
			"DOCUMENT_ROOT": root, "SERVER_PROTOCOL": r.Proto, "CONTENT_TYPE": r.Header.Get("Content-Type"),
		}
		if env != nil {
			// The proxy may describe the request, but never choose the script or mount.
			for _, key := range []string{"SERVER_ADDR", "SERVER_PORT", "SERVER_NAME", "SERVER_SOFTWARE", "GATEWAY_INTERFACE", "REMOTE_USER", "AUTH_TYPE"} {
				if v := env[key]; v != "" {
					server[key] = v
				}
			}
			if r.Host == "" {
				server["HTTP_HOST"] = server["SERVER_NAME"]
			}
			server["REMOTE_PORT"] = remotePort
			if r.TLS == nil && env["REQUEST_SCHEME"] == "https" {
				server["REQUEST_SCHEME"] = "https"
				server["HTTPS"] = "on"
				if env["SERVER_PORT"] == "" {
					server["SERVER_PORT"] = "443"
				}
			}
		}
		if r.TLS != nil {
			server["HTTPS"] = "on"
		}
		server["CONTENT_LENGTH"] = strconv.Itoa(len(body))
		for k, v := range r.Header {
			server["HTTP_"+strings.ToUpper(strings.ReplaceAll(k, "-", "_"))] = strings.Join(v, ", ")
		}
		cookies := map[string]string{}
		for _, c := range r.Cookies() {
			if _, exists := cookies[c.Name]; !exists {
				v, err := url.PathUnescape(c.Value)
				if err != nil {
					v = c.Value
				}
				cookies[c.Name] = v
			}
		}
		data, _ := json.Marshal([]any{server, cookies, form, fields})
		bodyExpr := "''"
		if len(body) > 0 {
			if cfg.Stdin == nil {
				bodyExpr = "file_get_contents('php://stdin')"
			} else {
				bodyExpr = "base64_decode('" + base64.StdEncoding.EncodeToString(body) + "')"
			}
		}
		src := fmt.Sprintf(`
[$_SERVER,$_COOKIE,$form,$fields]=json_decode(base64_decode('%s'),true);
$_COOKIE=(array)$_COOKIE;
$body=%s;
if (!gphp_request_body($body)) throw new RuntimeException('Cannot initialize request body');
parse_str($_SERVER['QUERY_STRING'],$_GET);
$_POST=[];
if ($form || $fields !== "") parse_str($form ? $body : $fields,$_POST);
unset($body,$form,$fields);
$_REQUEST=array_merge($_GET,$_POST);
register_shutdown_function(static function(){gphp_response(http_response_code()?:200,headers_list());});
require $_SERVER['SCRIPT_FILENAME'];`, base64.StdEncoding.EncodeToString(data), bodyExpr)
		if env != nil {
			src = finishPrelude + src
		}
		method := r.Method
		run := func(parent context.Context, release func()) {
			ctx, cancel := context.WithTimeout(parent, timeout)
			defer cancel()
			finished := false
			status := 200
			headers := []string{}
			var out, diagnostics strings.Builder
			c := cfg
			if c.Stdin == nil && len(body) > 0 {
				c.Stdin = bytes.NewReader(body)
			}
			c.Stdout, c.Stderr = &out, &diagnostics
			p, err := php.New(c)
			if err != nil {
				http.Error(w, "PHP startup failed", 500)
				return
			}
			if o.Setup != nil {
				if err := o.Setup(p); err != nil {
					p.Close()
					http.Error(w, "PHP setup failed", 500)
					return
				}
			}
			err = p.Bind("gphp_response", func(_ context.Context, args []php.Value) (php.Value, error) {
				if len(args) != 2 && (env == nil || len(args) != 3) {
					return php.Value{}, fmt.Errorf("invalid HTTP response")
				}
				code, err := php.As[int](args[0])
				if err != nil {
					return php.Value{}, err
				}
				fields, err := php.As[[]string](args[1])
				if err != nil {
					return php.Value{}, err
				}
				if finished {
					return php.ValueOf(false), nil
				}
				if len(args) == 3 {
					raw, err := php.As[string](args[2])
					if err != nil {
						return php.Value{}, err
					}
					data, err := base64.StdEncoding.DecodeString(raw)
					if err != nil || len(data) > 8<<20 || code < 200 || code > 599 {
						return php.Value{}, fmt.Errorf("invalid FastCGI response")
					}
					finished = true
					writeResponse(w, method, code, fields, string(data), "")
					release()
					return php.ValueOf(true), nil
				}
				status, headers = code, fields
				return php.Value{}, nil
			})
			var res php.Result
			if err == nil {
				res, err = p.Eval(ctx, src)
			}
			if code, ok := php.ExitCode(err); ok && code == 0 {
				err = nil
			}
			closeErr := p.Close()
			done()
			if finished {
				if err != nil || closeErr != nil || res.Error != nil {
					log.Printf("PHP after FastCGI response: %v %v %v", err, closeErr, res.Error)
				}
				return
			}
			if err != nil || closeErr != nil || res.Error != nil || status < 200 || status > 599 || len(res.Stdout)+len(res.Stderr)+out.Len()+diagnostics.Len() > 8<<20 {
				if ctx.Err() == context.Canceled {
					return
				}
				log.Printf("PHP request failed: %v %v %s%s", err, closeErr, res.Stderr, diagnostics.String())
				http.Error(w, "PHP request failed", 500)
				return
			}
			writeResponse(w, method, status, headers, res.Stdout, out.String())
		}
		if fcgi.ProcessEnv(r) != nil {
			// net/http/fcgi writes END_REQUEST as soon as ServeHTTP returns.
			parent := context.WithoutCancel(r.Context())
			ready := make(chan struct{})
			release := sync.OnceFunc(func() { close(ready) })
			async = true
			go func() { defer release(); defer done(); run(parent, release) }()
			<-ready
		} else {
			run(r.Context(), func() { fpm.Finish(w) })
		}
	})
}

func writeResponse(w http.ResponseWriter, method string, status int, headers []string, body, extra string) {
	for _, h := range headers {
		k, v, ok := strings.Cut(h, ":")
		if ok && !strings.EqualFold(k, "Content-Length") && !strings.EqualFold(k, "Transfer-Encoding") {
			w.Header().Add(k, strings.TrimSpace(v))
		}
	}
	w.WriteHeader(status)
	if method == http.MethodHead || status == http.StatusNoContent || status == http.StatusNotModified {
		return
	}
	if _, err := io.WriteString(w, body); err == nil && len(extra) > 0 {
		_, _ = io.WriteString(w, extra)
	}
}

// Keep flushed chunks until PHP has chosen between normal and early completion.
const finishPrelude = `
function fastcgi_finish_request(): bool {
    static $finished = false;
    if ($finished) return false;
    while (ob_get_level() > 1) {
        if (!@ob_end_flush()) return false;
    }
    $body = ($GLOBALS['__gphp_flushed'] ?? '') . (ob_get_level() ? ob_get_clean() : '');
    unset($GLOBALS['__gphp_flushed']);
    $finished = gphp_response(http_response_code() ?: 200, headers_list(), base64_encode($body));
    return $finished;
}
ob_start(static function($chunk, $phase) {
    if ($phase & PHP_OUTPUT_HANDLER_CLEAN) return '';
    $GLOBALS['__gphp_flushed'] = ($GLOBALS['__gphp_flushed'] ?? '') . $chunk;
    return ($phase & PHP_OUTPUT_HANDLER_FINAL) ? $GLOBALS['__gphp_flushed'] : '';
});
`
