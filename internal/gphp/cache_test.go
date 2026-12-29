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

func TestCompilerFixture(t *testing.T) {
	dir := t.TempDir()
	cc := dir + "/cc"
	if err := os.WriteFile(cc, []byte(`#!/bin/sh
case "$1" in
-dM) echo '#define __linux__ 1'
 echo '#define __x86_64__ 1'
 echo "$MACROS";;
-dumpmachine) echo "$TRIPLE";;
-E) echo "$SYSTEM_HEADER";;
*) exit 1;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", cc)
	for _, tc := range []struct{ macros, triple, want string }{
		{"#define __GLIBC__ 2", "", "glibc"},
		{"#define __UCLIBC__ 1\n#define __GLIBC__ 2", "", "uclibc"},
		{"#define __BIONIC__ 1", "", "bionic"},
		{"", "x86_64-linux-musl", "musl"},
		{"", "x86_64-linux-gnu", ""},
	} {
		t.Setenv("TRIPLE", tc.triple)
		t.Setenv("MACROS", tc.macros)
		got, err := probeABI(t.Context(), "linux", "amd64")
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Fatal(tc, got, err)
		}
	}
	for _, key := range []string{"SDKROOT", "CPATH", "C_INCLUDE_PATH", "MACOSX_DEPLOYMENT_TARGET", "LIBRARY_PATH", "DEVELOPER_DIR"} {
		t.Setenv(key, "")
	}
	key := func(header string) string {
		t.Setenv("SYSTEM_HEADER", header)
		k, err := packageCache(t.Context(), dir, "load", "fixture")
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	if k := key("old"); k != key("old") || k == key("new") {
		t.Fatal("compiler header cache mismatch")
	}
}
