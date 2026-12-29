// Package fpm runs one PHP request at a time in each child process.
// Only the parent owns the FastCGI listener. Private pipes carry requests,
// the final response and a separate notification when PHP has shut down.
package fpm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/gob"
	"errors"
	"io"
	"net/http"
	"net/http/fcgi"
	"net/url"
	"os"
	"os/exec"
)

type request struct {
	Method, Host, Remote, Proto string
	Path, RawPath, Query        string
	TLS                         bool
	Header                      http.Header
	Env                         map[string]string
	Body                        []byte
}

type response struct {
	Code   int
	Header http.Header
	Body   []byte
}

type writer struct {
	response
	output *gob.Encoder
	env    map[string]string
	sent   bool
	err    error
}

func (w *writer) Header() http.Header { return w.response.Header }
func (w *writer) WriteHeader(code int) {
	if w.Code == 0 {
		w.Code = code
	}
}
func (w *writer) Write(data []byte) (int, error) {
	w.WriteHeader(200)
	w.Body = append(w.Body, data...)
	return len(data), nil
}
func (w *writer) finish() {
	if !w.sent {
		w.sent = true
		w.WriteHeader(200)
		w.err = w.output.Encode(w.response)
	}
}

func Env(w http.ResponseWriter, r *http.Request) map[string]string {
	if child, ok := w.(*writer); ok {
		return child.env
	}
	return fcgi.ProcessEnv(r)
}

func Finish(w http.ResponseWriter) {
	if child, ok := w.(*writer); ok {
		child.finish()
	}
}

const childKey = "GPHP_FPM_CHILD"

func IsChild() bool { return os.Getenv(childKey) == "1" }

func Worker(h http.Handler) error {
	in, out := os.NewFile(3, "requests"), os.NewFile(4, "responses")
	defer in.Close()
	defer out.Close()
	dec, enc := gob.NewDecoder(in), gob.NewEncoder(out)
	for {
		var q request
		if err := dec.Decode(&q); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		r := &http.Request{Method: q.Method, Host: q.Host, RemoteAddr: q.Remote, Proto: q.Proto, URL: &url.URL{Path: q.Path, RawPath: q.RawPath, RawQuery: q.Query}, Header: q.Header, Body: io.NopCloser(bytes.NewReader(q.Body)), ContentLength: int64(len(q.Body))}
		if q.TLS {
			r.TLS = &tls.ConnectionState{HandshakeComplete: true}
		}
		w := &writer{response: response{Header: make(http.Header)}, output: enc, env: q.Env}
		h.ServeHTTP(w, r)
		w.finish()
		if w.err != nil {
			return w.err
		}
		if err := enc.Encode(true); err != nil {
			return err
		}
	}
}

type job struct {
	req   request
	reply chan response
}

func responder(ctx context.Context, jobs chan<- job, workers int) http.Handler {
	admission := make(chan struct{}, workers*2)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case admission <- struct{}{}:
			defer func() { <-admission }()
		default:
			http.Error(w, "FastCGI queue full", 503)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				http.Error(w, "request body too large", 413)
			} else {
				http.Error(w, "invalid request body", 400)
			}
			return
		}
		j := job{req: request{
			Method: r.Method, Host: r.Host, Remote: r.RemoteAddr, Proto: r.Proto,
			Path: r.URL.Path, RawPath: r.URL.RawPath, Query: r.URL.RawQuery,
			TLS: r.TLS != nil, Header: r.Header, Env: fcgi.ProcessEnv(r), Body: data,
		}, reply: make(chan response, 1)}
		select {
		case jobs <- j:
		case <-ctx.Done():
			http.Error(w, "pool stopping", 503)
			return
		}
		result := <-j.reply
		if result.Code == 0 {
			http.Error(w, "FastCGI worker failed", 502)
			return
		}
		for k, v := range result.Header {
			w.Header()[k] = v
		}
		w.WriteHeader(result.Code)
		_, _ = w.Write(result.Body)
	})
}

type child struct {
	cmd           *exec.Cmd
	input, output *os.File
	enc           *gob.Encoder
	dec           *gob.Decoder
	count         int
}

func start(image *os.File) (*child, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	req, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer req.Close()
	out, res, err := os.Pipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	defer res.Close()
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), childKey+"=1")
	cmd.ExtraFiles = []*os.File{req, res}
	if image != nil {
		cmd.ExtraFiles = append(cmd.ExtraFiles, image)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		in.Close()
		out.Close()
		return nil, err
	}
	return &child{cmd: cmd, input: in, output: out, enc: gob.NewEncoder(in), dec: gob.NewDecoder(out)}, nil
}

func (c *child) run(j job) error {
	var result response
	err := c.enc.Encode(j.req)
	if err == nil {
		err = c.dec.Decode(&result)
	}
	if err != nil {
		j.reply <- response{}
		return err
	}
	j.reply <- result
	var done bool
	return c.dec.Decode(&done)
}
