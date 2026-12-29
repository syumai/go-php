package app

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	php "github.com/syumai/go-php"
)

func TestSelection(t *testing.T) {
	s := Spec{Jobs: 1, Tests: []string{"a.php", "b.php"}, TestPattern: "^a"}
	tests, err := s.SelectedTests()
	if err != nil || !slices.Equal(tests, []string{"a.php"}) || len(s.Tests) != 2 {
		t.Fatal(tests, err)
	}
	for _, v := range []string{"missing", "["} {
		s.TestPattern = v
		if _, err := s.SelectedTests(); err == nil {
			t.Fatal(v)
		}
	}
}
func TestSuite(t *testing.T) {
	files := fstest.MapFS{"a.php": {Data: []byte("<?php exit(0);")}, "b.php": {Data: []byte("<?php exit(1);")}}
	s := Spec{Jobs: 2, Test: true, Tests: []string{"a.php", "b.php", "a.php"}, ReadOnly: true}
	if status, err := s.Execute(t.Context(), "", files, nil); status != 1 || err != nil {
		t.Fatal(status, err)
	}
	s.TestPattern = "^a"
	if status, err := s.Execute(t.Context(), "", files, nil); status != 0 || err != nil {
		t.Fatal(status, err)
	}
	s.TestTimeout = time.Nanosecond
	if out := s.runTest(t.Context(), php.Config{FS: files}, "a.php"); !errors.Is(out.err, context.DeadlineExceeded) {
		t.Fatal(out.err)
	}
}
