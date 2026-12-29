package gphp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

func TestExtensionMode(t *testing.T) {
	for _, tc := range []struct {
		native string
		want   string
	}{
		{"", "link"}, {"link", "link"}, {"load", "load"},
		{"wasm", ""}, {"invalid", ""},
	} {
		t.Setenv("GPHPNATIVE", tc.native)
		got, err := extensionMode()
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("native=%q: got %q, %v", tc.native, got, err)
		}
	}
}

func TestRemovedPureGoFlag(t *testing.T) {
	for _, command := range [][]string{{"build"}, {"http", "build"}, {"test", "-c"}, {"image", "build"}} {
		if code, err := Run(t.Context(), append(command, "-purego")); code != 2 || err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
			t.Fatalf("%v: %d %v", command, code, err)
		}
	}
}

func TestMemoryFlag(t *testing.T) {
	for _, size := range []string{"1", "4096", "-1", "18446744073709551615"} {
		if code, err := Run(t.Context(), []string{"run", "-memory-mib", size, "-r", ""}); code != 2 || err == nil {
			t.Fatal(size, code, err)
		}
	}
	if code, err := Run(t.Context(), []string{"run", "-memory-mib", "128", "-r", "exit(13);"}); code != 13 || err != nil {
		t.Fatal(code, err)
	}
}
