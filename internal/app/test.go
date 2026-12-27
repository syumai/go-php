package app

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	php "github.com/syumai/go-php"
)

func (s *Spec) TestFlags(f *flag.FlagSet) {
	if s.Jobs == 0 {
		s.Jobs = 1
	}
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
			if name == dir || strings.HasSuffix(name, "Test.php") || strings.HasSuffix(name, ".test.php") || strings.HasPrefix(d.Name(), "test_") && strings.HasSuffix(name, ".php") {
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

func (s Spec) runTests(ctx context.Context, cfg php.Config) (int, error) {
	if s.Jobs < 1 {
		return 2, fmt.Errorf("-j must be positive")
	}
	type outcome struct {
		stdout, stderr strings.Builder
		code           int
		err            error
	}
	results := make([]outcome, len(s.Tests))
	work := make(chan int)
	var wg sync.WaitGroup
	for range min(s.Jobs, len(s.Tests)) {
		wg.Go(func() {
			for i := range work {
				out := &results[i]
				c := cfg
				c.Stdout, c.Stderr = &out.stdout, &out.stderr
				out.code, out.err = s.executePHP(ctx, c, func(p *php.PHP) error { return p.RunFile(ctx, s.Tests[i], nil) })
			}
		})
	}
	for i := range s.Tests {
		work <- i
	}
	close(work)
	wg.Wait()
	failed := 0
	for i := range results {
		v := &results[i]
		status := "ok"
		if v.err != nil || v.code != 0 {
			failed++
			status = "FAIL"
		}
		fmt.Println(status, s.Tests[i])
		if v.err != nil {
			fmt.Fprintln(os.Stderr, v.err)
		}
		if s.Verbose || status == "FAIL" {
			fmt.Print(v.stdout.String())
			fmt.Fprint(os.Stderr, v.stderr.String())
		}
	}
	fmt.Printf("%d tests, %d failed\n", len(results), failed)
	if failed != 0 {
		return 1, nil
	}
	return 0, nil
}
