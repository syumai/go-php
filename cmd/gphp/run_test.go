package main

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
		if code, err := run(append([]string{"run", "-timeout=1ns"}, args...)); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("%v: exit %d, err %v", args, code, err)
		}
		if code, err := run(append([]string{"run", "-timeout=5s"}, args...)); err != nil || code != 42 {
			t.Fatalf("%v: exit %d, err %v", args, code, err)
		}
	}
}
