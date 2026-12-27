package php_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	php "github.com/syumai/go-php"
)

func TestEval(t *testing.T) {
	ctx := t.Context()
	var out strings.Builder
	start := func() *php.PHP {
		s, err := php.New(php.Config{Stdout: &out})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	s, other := start(), start()
	check := func(s *php.PHP, code, want string) {
		t.Helper()
		r, err := s.Eval(ctx, code)
		if err != nil || r.Error != nil || r.Stderr != "" || r.Stdout != want {
			t.Fatal(r, err)
		}
	}
	check(s, `$x=41;function inc($n){return $n+1;} class Box { public $n=0; } $box=new Box;echo inc($x);`, "42")
	check(s, `ob_start();echo ++$box->n;`, "1")
	inspect := `echo json_encode([isset($x),function_exists('inc'),class_exists('Box')]);`
	check(s, inspect, "[true,true,true]")
	check(other, inspect, "[false,false,false]")
	r, err := s.Eval(ctx, "echo ;")
	if err != nil || r.Error == nil || !strings.Contains(r.Stderr, "Parse error") {
		t.Fatal(r, err)
	}
	check(s, `try{throw new Exception;}catch(Exception $e){echo ++$box->n;} register_shutdown_function(function(){echo "done";});`, "2")
	err = s.Close()
	if err != nil || out.String() != "done" {
		t.Fatal(r, err)
	}
	if _, err = s.Eval(ctx, ""); !errors.Is(err, php.ErrClosed) {
		t.Fatal(err)
	}
}

func TestEvalTerminal(t *testing.T) {
	for _, tc := range []struct {
		code string
		exit int
		err  error
	}{
		{"exit;", 0, nil}, {"exit(42);", 42, nil}, {"throw new Exception('fail');", -1, nil},
		{"echo str_repeat('x',8388609);", -1, php.ErrOutputLimit},
		{"while(true){}", -1, context.DeadlineExceeded},
	} {
		s, err := php.New(php.Config{})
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
		if tc.exit >= 0 {
			if code, ok := php.ExitCode(err); !ok || code != tc.exit {
				t.Fatal(tc.code, err)
			}
		} else if !errors.Is(err, tc.err) || (tc.err == nil && r.Error == nil) {
			t.Fatal(tc.code, r.Error, err)
		}
		if _, err = s.Eval(t.Context(), ""); !errors.Is(err, php.ErrClosed) {
			t.Fatal(err)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEvalOwnedResponse(t *testing.T) {
	p, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var results []php.Result
	for _, size := range []int{127, 128, 16383, 16384, 1 << 20} {
		code := "echo str_repeat('x', " + strconv.Itoa(size) + ");"
		r, err := p.Eval(t.Context(), code+strings.Repeat(" ", size-len(code)))
		if err != nil || r.Error != nil || len(r.Stdout) != size {
			t.Fatalf("size %d: %v %v", size, err, r.Error)
		}
		results = append(results, r)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if strings.Trim(r.Stdout, "x") != "" {
			t.Fatal("response changed after guest memory reuse")
		}
	}
}
