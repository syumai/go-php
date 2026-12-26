package php_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	php "github.com/syumai/go-php"
)

func TestSession(t *testing.T) {
	ctx := t.Context()
	start := func() *php.Session {
		s, err := php.NewSession(ctx, php.Config{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close(context.Background()) })
		return s
	}
	s, other := start(), start()
	check := func(s *php.Session, code, want string) {
		t.Helper()
		r, err := s.Eval(ctx, code)
		if err != nil || r.Status != 0 || r.Stderr != "" || r.Stdout != want {
			t.Fatal(r, err)
		}
	}
	check(s, `$x=41;function inc($n){return $n+1;} class Box { public $n=0; } $box=new Box;echo inc($x);`, "42")
	check(s, `ob_start();echo ++$box->n;`, "1")
	inspect := `echo json_encode([isset($x),function_exists('inc'),class_exists('Box')]);`
	check(s, inspect, "[true,true,true]")
	check(other, inspect, "[false,false,false]")
	r, err := s.Eval(ctx, "echo ;")
	if err != nil || r.Status != 2 || !strings.Contains(r.Stderr, "Parse error") {
		t.Fatal(r, err)
	}
	check(s, `try{throw new Exception;}catch(Exception $e){echo ++$box->n;} register_shutdown_function(function(){echo "done";});`, "2")
	r, err = s.Close(ctx)
	if err != nil || r.Stdout != "done" {
		t.Fatal(r, err)
	}
	if _, err = s.Eval(ctx, ""); !errors.Is(err, php.ErrSessionClosed) {
		t.Fatal(err)
	}
}

func TestSessionTerminal(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int32
		err    error
	}{
		{"exit;", 256, nil}, {"exit(42);", 298, nil}, {"throw new Exception('fail');", 4, nil},
		{"echo str_repeat('x',8388609);", 3, php.ErrOutputLimit},
		{"while(true){}", 0, context.DeadlineExceeded},
	} {
		s, err := php.NewSession(t.Context(), php.Config{})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		if tc.err == context.DeadlineExceeded {
			cancel()
			ctx, cancel = context.WithTimeout(t.Context(), 20*time.Millisecond)
		}
		r, err := s.Eval(ctx, tc.code)
		cancel()
		if !errors.Is(err, tc.err) || r.Status != tc.status {
			t.Fatalf("%s: status %d, err %v", tc.code, r.Status, err)
		}
		if _, err = s.Eval(t.Context(), ""); !errors.Is(err, php.ErrSessionClosed) {
			t.Fatal(err)
		}
		if _, err = s.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDocumentShutdown(t *testing.T) {
	ctx := t.Context()
	rt, err := php.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	for _, end := range []string{"", "exit;"} {
		r, err := rt.Run(ctx, `<?php register_shutdown_function(function(){echo "end";}); echo "start";`+end)
		if err != nil || r.Status != 0 || r.Stdout != "startend" {
			t.Fatal(r, err)
		}
	}
}
