// Package phphttp serves PHP front controllers through net/http.
package phphttp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	php "github.com/syumai/go-php"
)

// Handler starts an independent interpreter per request, using a trusted
// entry point in the mounted tree. It supports query strings, cookies, URL-encoded forms and raw bodies up to 2 MiB.
// The handler captures output and reserves gphp_response for response metadata.
func Handler(cfg php.Config, entry string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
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
		contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		form := r.Method == http.MethodPost && contentType == "application/x-www-form-urlencoded"
		script := "/" + entry
		scheme, port := "http", "80"
		if r.TLS != nil {
			scheme, port = "https", "443"
		}
		host := r.Host
		if name, p, err := net.SplitHostPort(host); err == nil {
			host, port = name, p
		}
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		server := map[string]string{
			"REQUEST_METHOD": r.Method, "REQUEST_URI": r.URL.RequestURI(), "QUERY_STRING": r.URL.RawQuery,
			"HTTP_HOST": r.Host, "SERVER_NAME": host, "SERVER_PORT": port, "REQUEST_SCHEME": scheme,
			"REMOTE_ADDR": remote, "SCRIPT_FILENAME": script, "SCRIPT_NAME": "/" + path.Base(script),
			"DOCUMENT_ROOT": path.Dir(script), "SERVER_PROTOCOL": r.Proto, "CONTENT_TYPE": r.Header.Get("Content-Type"),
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
			cookies[c.Name] = c.Value
		}
		data, _ := json.Marshal([]any{server, cookies, form})
		src := fmt.Sprintf(`
[$_SERVER,$_COOKIE,$form]=json_decode(base64_decode('%s'),true);
$_COOKIE=(array)$_COOKIE;
$body=base64_decode('%s');
if (!gphp_request_body($body)) throw new RuntimeException('Cannot initialize request body');
parse_str($_SERVER['QUERY_STRING'],$_GET);
$_POST=[];
if ($form) parse_str($body,$_POST);
unset($body,$form);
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
		fmt.Fprint(w, res.Stdout, out.String())
	})
}
