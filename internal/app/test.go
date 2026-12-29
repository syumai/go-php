package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	php "github.com/syumai/go-php"
)

func (s *Spec) TestFlags(f *flag.FlagSet) {
	if s.Jobs == 0 {
		s.Jobs = 1
	}
	f.BoolVar(&s.JSON, "json", s.JSON, "emit one JSON result per test")
	f.BoolVar(&s.PHPUnit, "phpunit", s.PHPUnit, "execute each selected path with vendor/bin/phpunit")
	f.BoolVar(&s.Isolate, "isolate", s.Isolate, "run each test in a separate process")
	f.BoolVar(&s.ReadOnly, "readonly", s.ReadOnly, "share one read-only application snapshot")
	f.StringVar(&s.TestPattern, "run", s.TestPattern, "run tests whose relative paths match the regular expression")
	f.DurationVar(&s.TestTimeout, "timeout", s.TestTimeout, "time limit per test (zero disables)")
	f.BoolVar(&s.Verbose, "v", s.Verbose, "print successful test output")
	f.IntVar(&s.Jobs, "j", s.Jobs, "parallel tests")
}

func Discover(files fs.FS, paths []string) ([]string, error) {
	var tests []string
	for _, dir := range paths {
		dir = filepath.ToSlash(filepath.Clean(dir))
		err := fs.WalkDir(files, dir, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if name == dir || strings.HasSuffix(name, ".phpt") || strings.HasSuffix(name, "Test.php") || strings.HasSuffix(name, ".test.php") || strings.HasPrefix(d.Name(), "test_") && strings.HasSuffix(name, ".php") {
				tests = append(tests, name)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf("no PHP test scripts found")
	}
	slices.Sort(tests)
	return slices.Compact(tests), nil
}

// SelectedTests keeps the compiled suite intact so filters can be overridden at launch.
func (s Spec) SelectedTests() ([]string, error) {
	if s.Jobs < 1 {
		return nil, fmt.Errorf("-j must be positive")
	}
	if s.TestTimeout < 0 {
		return nil, fmt.Errorf("-timeout cannot be negative")
	}
	if s.TestPattern == "" {
		return s.Tests, nil
	}
	re, err := regexp.Compile(s.TestPattern)
	if err != nil {
		return nil, fmt.Errorf("-run: %w", err)
	}
	var tests []string
	for _, name := range s.Tests {
		if re.MatchString(name) {
			tests = append(tests, name)
		}
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf("no test paths match %q", s.TestPattern)
	}
	return tests, nil
}

const testChildKey = "GPHP_TEST_CHILD"

// Re-exec the same CLI, extension runner or packaged suite. Only an exact
// member of the selected suite can become the child entry point.
func (s *Spec) selectChild(name string) error {
	tests, err := s.SelectedTests()
	if err != nil {
		return err
	}
	if !slices.Contains(tests, name) {
		return fmt.Errorf("unknown isolated test %q", name)
	}
	s.Entry = name
	return os.Unsetenv(testChildKey)
}

func runTestProcess(ctx context.Context, name string, out *outcome) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), testChildKey+"="+name)
	cmd.Stdout, cmd.Stderr = &out.stdout, &out.stderr
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	if cmd.ProcessState != nil {
		if st, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && st.Signaled() {
			out.signal = st.Signal().String()
			out.code = -1
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// Keep draining after the cap so an isolated child cannot block on a pipe.
const testStreamLimit = 8 << 20

type testOutput struct {
	buf       strings.Builder
	truncated bool
}

func (w *testOutput) Write(p []byte) (int, error) {
	keep := min(len(p), testStreamLimit-w.buf.Len())
	w.buf.Write(p[:keep])
	if keep < len(p) {
		w.truncated = true
	}
	return len(p), nil
}

func (w *testOutput) String() string {
	if w.truncated {
		return w.buf.String() + "\n[gphp: test output truncated at 8 MiB]\n"
	}
	return w.buf.String()
}

func (s Spec) testScript(ctx context.Context, c php.Config, name string) (int, error) {
	return s.executePHP(ctx, c, func(p *php.PHP) error {
		if strings.HasSuffix(name, ".phpt") {
			return runPHPT(ctx, p, c, name)
		}
		if s.PHPUnit {
			return p.RunFile(ctx, "vendor/bin/phpunit", []string{name})
		}
		if err := p.RunFile(ctx, name, nil); err != nil {
			return err
		}
		// Inspect actual inheritance, including imported aliases and indirect subclasses.
		result, err := p.Eval(ctx, `(static function(){
 if (!class_exists('PHPUnit\Framework\TestCase',false)) return;
 foreach(get_declared_classes() as $class){
 if(is_subclass_of($class,'PHPUnit\Framework\TestCase') && (new ReflectionClass($class))->getFileName() === realpath(base64_decode('`+base64.StdEncoding.EncodeToString([]byte("/"+name))+`'))) {echo $class;break;}
 }
 })();`)
		if err != nil {
			return err
		}
		if result.Error != nil {
			return result.Error
		}
		if result.Stdout != "" {
			return fmt.Errorf("%s declares PHPUnit class %s, use gphp test -phpunit or gphp run vendor/bin/phpunit", name, result.Stdout)
		}
		return nil
	})
}

type outcome struct {
	elapsed        time.Duration
	stdout, stderr testOutput
	signal         string
	code           int
	err            error
}

func (s Spec) runTest(ctx context.Context, c php.Config, name string) *outcome {
	if s.TestTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.TestTimeout)
		defer cancel()
	}
	out := new(outcome)
	start := time.Now()
	defer func() { out.elapsed = time.Since(start) }()
	if s.Isolate {
		out.err = runTestProcess(ctx, name, out)
		if e, ok := out.err.(*exec.ExitError); ok {
			out.code = e.ExitCode()
			if out.code == skipCode && strings.HasSuffix(name, ".phpt") {
				out.err = skipped
				out.code = 0
			}
		}
		return out
	}
	c.Stdout, c.Stderr = &out.stdout, &out.stderr
	out.code, out.err = s.testScript(ctx, c, name)
	return out
}

func (s Spec) runTests(ctx context.Context, cfg php.Config) (int, error) {
	tests, err := s.SelectedTests()
	if err != nil {
		return 2, err
	}
	// A sliding window bounds retained output while preserving discovery order.
	slots := make([]chan *outcome, min(s.Jobs, len(tests)))
	launch := func(slot chan *outcome, name string) { go func() { slot <- s.runTest(ctx, cfg, name) }() }
	for i := range slots {
		slots[i] = make(chan *outcome, 1)
		launch(slots[i], tests[i])
	}
	failed, skips := 0, 0
	for i, name := range tests {
		slot := slots[i%len(slots)]
		v := <-slot
		if next := i + len(slots); next < len(tests) {
			launch(slot, tests[next])
		}
		status := "ok"
		if errors.Is(v.err, skipped) {
			status = "SKIP"
			skips++
			v.code = 0
		} else if v.err != nil || v.code != 0 {
			failed++
			status = "FAIL"
		}
		if s.JSON {
			record := map[string]any{"path": name, "status": status, "elapsed_ns": v.elapsed, "exit_code": v.code}
			if v.signal != "" {
				record["signal"] = v.signal
			}
			if v.err != nil {
				record["error"] = v.err.Error()
			}
			if s.Verbose || status == "FAIL" {
				record["stdout"] = v.stdout.String()
				record["stderr"] = v.stderr.String()
			}
			if err := json.NewEncoder(os.Stdout).Encode(record); err != nil {
				return 1, err
			}
			continue
		}
		fmt.Println(status, name)
		if v.err != nil {
			fmt.Fprintln(os.Stderr, v.err)
		}
		if s.Verbose || status == "FAIL" {
			fmt.Print(v.stdout.String())
			fmt.Fprint(os.Stderr, v.stderr.String())
		}
	}
	if !s.JSON {
		if skips > 0 {
			fmt.Printf("%d skipped\n", skips)
		}
		fmt.Printf("%d tests, %d failed\n", len(tests), failed)
	}
	if failed != 0 {
		return 1, nil
	}
	return 0, nil
}
