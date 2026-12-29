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
	"time"

	php "github.com/syumai/go-php"
)

// Options configures a PHP front controller.
type Options struct {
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
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			if _, ok := err.(*http.MaxBytesError); ok {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "invalid request body", http.StatusBadRequest)
			}
			return
		}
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
		script := path.Join("/", entry)
		root := path.Dir(script)
		if o.DocumentRoot != "" {
			root = path.Join("/", o.DocumentRoot)
		}
		name := strings.TrimPrefix(script, strings.TrimSuffix(root, "/"))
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
		if env := fcgi.ProcessEnv(r); env != nil {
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
		src := fmt.Sprintf(`
[$_SERVER,$_COOKIE,$form,$fields]=json_decode(base64_decode('%s'),true);
$_COOKIE=(array)$_COOKIE;
$body=base64_decode('%s');
if (!gphp_request_body($body)) throw new RuntimeException('Cannot initialize request body');
parse_str($_SERVER['QUERY_STRING'],$_GET);
$_POST=[];
if ($form || $fields !== "") parse_str($form ? $body : $fields,$_POST);
unset($body,$form,$fields);
$_REQUEST=array_merge($_GET,$_POST);
register_shutdown_function(static function(){gphp_response(http_response_code()?:200,headers_list());});
require $_SERVER['SCRIPT_FILENAME'];`, base64.StdEncoding.EncodeToString(data), base64.StdEncoding.EncodeToString(body))
		status := 200
		headers := []string{}
		var out, diagnostics strings.Builder
		c := cfg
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
			if len(args) != 2 {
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
		if err != nil || closeErr != nil || res.Error != nil || status < 200 || status > 599 || len(res.Stdout)+len(res.Stderr)+out.Len()+diagnostics.Len() > 8<<20 {
			if ctx.Err() == context.Canceled {
				return
			}
			log.Printf("PHP request failed: %v %v %s%s", err, closeErr, res.Stderr, diagnostics.String())
			http.Error(w, "PHP request failed", 500)
			return
		}
		for _, h := range headers {
			k, v, ok := strings.Cut(h, ":")
			if ok && !strings.EqualFold(k, "Content-Length") && !strings.EqualFold(k, "Transfer-Encoding") {
				w.Header().Add(k, strings.TrimSpace(v))
			}
		}
		w.WriteHeader(status)
		if r.Method == http.MethodHead || status == http.StatusNoContent || status == http.StatusNotModified {
			return
		}
		if _, err := io.WriteString(w, res.Stdout); err == nil && out.Len() > 0 {
			_, _ = io.WriteString(w, out.String())
		}
	})
}
