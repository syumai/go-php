package gphp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRunTimeout(t *testing.T) {
	script := filepath.Join(t.TempDir(), "test.php")
	if err := os.WriteFile(script, []byte("<?php exit(42);"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{script}, {"-r", "exit(42);"}} {
		if code, err := Run(t.Context(), append([]string{"run", "-timeout=1ns"}, args...)); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("%v: exit %d, err %v", args, code, err)
		}
		if code, err := Run(t.Context(), append([]string{"run", "-timeout=5s"}, args...)); err != nil || code != 42 {
			t.Fatalf("%v: exit %d, err %v", args, code, err)
		}
	}
}

func TestInterpreterFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, source := range map[string]string{"hello.php": "<?php exit($argv[1] === 'x' ? 4 : 5);", "bad.php": "<?php echo ;"} {
		if err := os.WriteFile(name, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"-l", "hello.php"}, 0},
		{[]string{"-l", "bad.php"}, 1},
		{[]string{"-f", "hello.php", "--", "x"}, 4},
		{[]string{"-r", ""}, 0},
		{[]string{"-r", "exit(6);"}, 6},
	} {
		if code, err := Run(t.Context(), append([]string{"run"}, tc.args...)); code != tc.want || err != nil {
			t.Errorf("%v: got %d, %v", tc.args, code, err)
		}
	}
}
func TestProjectSync(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("public", 0755); err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string]string{"composer.json": "{}", "composer.lock": "invalid", "public/index.php": "<?php exit(7);"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Run(t.Context(), []string{"run", "public/index.php"}); err == nil {
		t.Fatal("missing lock validation")
	}
	if code, err := Run(t.Context(), []string{"run", "-no-sync", "public/index.php"}); code != 7 || err != nil {
		t.Fatal(code, err)
	}
}

func TestPureGoRequiresBuild(t *testing.T) {
	for _, args := range [][]string{{"test", "-purego"}, {"run", "-purego", "-r", "echo 1;"}, {"http", "run", "-purego", "index.php"}} {
		if code, err := Run(t.Context(), args); code != 2 || err == nil {
			t.Errorf("%v: exit %d, err %v", args, code, err)
		}
	}
}

func TestPECLConflictsWithPureGo(t *testing.T) {
	for _, args := range [][]string{
		{"build", "-pecl", "-purego"},
		{"test", "-c", "-pecl", "-purego"},
		{"http", "build", "-pecl", "-purego"},
		{"image", "build", "-pecl", "-purego"},
	} {
		code, err := Run(t.Context(), args)
		if code != 2 || err == nil || err.Error() != "-pecl cannot be combined with -purego" {
			t.Fatalf("%v: %d %v", args, code, err)
		}
	}
}
