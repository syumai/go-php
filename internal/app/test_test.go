package app

import (
	"context"
	"errors"
	"slices"
	"strings"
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

func TestOutputLimit(t *testing.T) {
	var out testOutput
	out.Write(make([]byte, testStreamLimit-1))
	if n, err := out.Write([]byte("overflow")); err != nil || n != 8 || out.buf.Len() != testStreamLimit || !strings.Contains(out.String(), "truncated") {
		t.Fatal(n, err)
	}
}

func TestChildSelection(t *testing.T) {
	s := Spec{Jobs: 1, Tests: []string{"a.php", "b.php"}, TestPattern: "^b"}
	if err := s.selectChild("a.php"); err == nil {
		t.Fatal("ran filtered test")
	}
}

func TestUnexecutedPHPUnit(t *testing.T) {
	files := fstest.MapFS{"ExampleTest.php": {Data: []byte(`<?php namespace PHPUnit\Framework; class TestCase{} class ExampleTest extends TestCase {function testFail(){throw new \Exception;}}`)}}
	s := Spec{Test: true}
	if code, err := s.testScript(t.Context(), php.Config{FS: files}, "ExampleTest.php"); code == 0 || err == nil || !strings.Contains(err.Error(), "-phpunit") {
		t.Fatal(code, err)
	}
}

func TestPHPT(t *testing.T) {
	for _, tc := range []struct {
		body          string
		skipped, fail bool
	}{
		{"--EXTENSIONS--\njson\n--FILE--\n<?= 42 ?>\n--EXPECT--\n42", false, false},
		{"--FILE--\n<?= 41 ?>\n--EXPECT--\n42", false, true},
		{"--SKIPIF--\n<?php die('skip unavailable'); ?>\n--FILE--\n<?= 42 ?>\n--EXPECT--\n41", true, false},
		{"--FILE--\n<?= 'n=42 (x)' ?>\n--EXPECTF--\nn=%d (%r[x-z]%r)", false, false},
		{"--FILE--\n<?php echo 'foofoo';exit(0); ?>\n--EXPECTREGEX--\n(foo)\\1", false, false},
		{"--FILE--\n<?= 'x42' ?>\n--EXPECTF--\n%d", false, true},
		{"--FILE--\n<?= 42 ?>\n--EXPECTREGEX--\n[", false, true},
		{"--FILE--\n<?= 42 ?>\n--EXPECT--\n42\n--EXPECTF--\n%d", false, true},
		{"--INI--\nprecision=7\n--FILE--\n<?= ini_get('precision') ?>\n--EXPECT--\n7", false, false},
		{"--FILE--\n<?= __DIR__,':',__FILE__,':__DIR__' ?>\n--EXPECT--\n/:/case.php:__DIR__", false, false},
		{"--INI--\nfoo=1\n--FILE--\n<?= 42 ?>\n--EXPECT--\n42", false, true},
	} {
		files := fstest.MapFS{"case.phpt": {Data: []byte("--TEST--\nfixture\n" + tc.body)}}
		_, err := (Spec{}).testScript(t.Context(), php.Config{FS: files}, "case.phpt")
		if errors.Is(err, skipped) != tc.skipped || (err != nil) != (tc.fail || tc.skipped) {
			t.Fatal(tc.body, err)
		}
	}
}
