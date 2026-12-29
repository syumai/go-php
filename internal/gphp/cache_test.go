package gphp

import (
	"os"
	"strings"
	"testing"
)

func TestPlanRejectsExecutionModes(t *testing.T) {
	for _, args := range [][]string{{"-r", "echo 123;"}, {"-"}, {"-v"}, {"-l", "file.php"}} {
		if code, err := Run(t.Context(), append([]string{"run", "-plan"}, args...)); code != 2 || err == nil {
			t.Fatalf("%v: %v %v", args, code, err)
		}
	}
}

func TestNativeTargetMismatch(t *testing.T) {
	t.Setenv("GOARCH", "invalid")
	t.Setenv("CC", "missing")
	if _, err := nativeABI(t.Context()); err == nil || !strings.Contains(err.Error(), "build host") {
		t.Fatal(err)
	}
}

func TestCacheIncludesHeaders(t *testing.T) {
	dir := t.TempDir()
	key := func(data string) string {
		if err := os.WriteFile(dir+"/extension.h", []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		k, err := cachePath("native", dir, "link")
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	if first := key("old"); first != key("old") || first == key("new") {
		t.Fatal("unstable or stale native cache key")
	}
}
