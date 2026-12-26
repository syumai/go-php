package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	php "github.com/syumai/go-php"
)

func (s *Spec) HTTPFlags(f *flag.FlagSet) {
	if s.Addr == "" {
		s.Addr = "localhost:8080"
	}
	f.BoolVar(&s.ReadOnly, "readonly", s.ReadOnly, "snapshot the application once and reject writes")
	f.StringVar(&s.Addr, "addr", s.Addr, "HTTP listen address")
}

func (s Spec) serve(rt *php.Runtime) error {
	server := http.Server{Addr: s.Addr, Handler: handler(rt, s.Entry), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("serving /%s on %s", s.Entry, s.Addr)
	return server.ListenAndServe()
}

func handler(rt *php.Runtime, entry string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", 400)
			return
		}
		script := "/" + entry
		server := map[string]string{"REQUEST_METHOD": r.Method, "REQUEST_URI": r.URL.RequestURI(), "QUERY_STRING": r.URL.RawQuery, "HTTP_HOST": r.Host, "SCRIPT_FILENAME": script, "SCRIPT_NAME": "/" + path.Base(script), "DOCUMENT_ROOT": path.Dir(script), "SERVER_PROTOCOL": r.Proto, "CONTENT_TYPE": r.Header.Get("Content-Type")}
		for k, v := range r.Header {
			server["HTTP_"+strings.ToUpper(strings.ReplaceAll(k, "-", "_"))] = strings.Join(v, ", ")
		}
		cookies := map[string]string{}
		for _, c := range r.Cookies() {
			cookies[c.Name] = c.Value
		}
		data, _ := json.Marshal([]any{server, cookies, r.PostForm.Encode()})
		src := fmt.Sprintf(`<?php
[$_SERVER,$_COOKIE,$post]=json_decode(base64_decode('%s'),true);
parse_str($_SERVER['QUERY_STRING'],$_GET);parse_str($post,$_POST);unset($post);
$_REQUEST=array_merge($_GET,$_POST);
register_shutdown_function(static function(){go_call(json_encode([http_response_code()?:200,headers_list()]));});
require $_SERVER['SCRIPT_FILENAME'];`, base64.StdEncoding.EncodeToString(data))
		status := 200
		headers := []string{}
		res, err := rt.RunWithHost(ctx, src, func(_ context.Context, input string) (string, error) {
			meta := []any{&status, &headers}
			return "", json.Unmarshal([]byte(input), &meta)
		})
		if err != nil || res.Status != 0 || status < 200 || status > 599 {
			log.Printf("PHP request failed: %v %s", err, res.Stderr)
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
		fmt.Fprint(w, res.Stdout)
	})
}
