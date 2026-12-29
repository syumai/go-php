package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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
		{"--ENV--\nFOO=a=b\n--STDIN--\nx\r\ny\n--FILE--\n<?= getenv('FOO'),bin2hex(stream_get_contents(STDIN)) ?>\n--EXPECT--\na=b780d0a790a", false, false},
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

func TestPHPTCleanup(t *testing.T) {
	for _, tc := range []struct {
		skip, body, clean string
		fail, skipped     bool
	}{
		{"define('FROM_SKIP',1);", "echo defined('FROM_SKIP')?'leak':'ok';", "", false, false},
		{"", "echo 'wrong';", "", true, false},
		{"", "echo 'ok';exit(0);", "", false, false},
		{"", "exit(1);", "", true, false},
		{"", "echo 'ok';", "echo 'unexpected';", true, false},
		{"echo 'skip fixture';", "", "", false, true},
	} {
		dir := t.TempDir()
		source := "--TEST--\ncleanup\n--SKIPIF--\n<?php " + tc.skip + " ?>\n--FILE--\n<?php file_put_contents('/marker','1');" + tc.body + " ?>\n--CLEAN--\n<?php unlink('/marker');file_put_contents('/clean','1');" + tc.clean + " ?>\n--EXPECT--\nok\n"
		if err := os.WriteFile(filepath.Join(dir, "test.phpt"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		code, err := (Spec{}).testScript(t.Context(), php.Config{Root: dir}, "test.phpt")
		if errors.Is(err, skipped) != tc.skipped || ((err != nil || code != 0) && !tc.skipped) != tc.fail {
			t.Fatalf("%+v: %d %v", tc, code, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "marker")); !os.IsNotExist(err) {
			t.Fatalf("%+v marker remains", tc)
		}
		if _, err := os.Stat(filepath.Join(dir, "clean")); (err == nil) == tc.skipped {
			t.Fatalf("%+v CLEAN: %v", tc, err)
		}
	}
}

func TestPHPTSourceShadow(t *testing.T) {
	dir := t.TempDir()
	sibling := filepath.Join(dir, "case.php")
	for name, data := range map[string]string{"case.php": "original", "case.phpt": "--TEST--\nread\n--FILE--\n<?php echo substr(file_get_contents(__FILE__),0,5);file_put_contents(__FILE__,'changed'); ?>\n--EXPECT--\n<?php\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if code, err := (Spec{}).testScript(t.Context(), php.Config{Root: dir}, "case.phpt"); err != nil || code != 0 {
		t.Fatal(code, err)
	}
	if b, err := os.ReadFile(sibling); err != nil || string(b) != "original" {
		t.Fatal(string(b), err)
	}
}
