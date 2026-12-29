package gphp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativePackages(t *testing.T) {
	for _, key := range []string{"pecl:stem@1.5.1", "pecl:base58", "pecl:LZF", "pecl:uuid@1.3.0", "pie:pecl/lzf@1.7.1", "pie:pecl/uuid"} {
		r, err := lookupRelease(key)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err = r.extract([]byte("changed"), dir); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatal(err)
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
			t.Fatal(entries, err)
		}
	}
	for _, key := range []string{"pecl:uuid@", "pie:pecl/lzf@1.0", "pecl:unknown", "pie:other/uuid"} {
		if _, err := lookupRelease(key); err == nil {
			t.Error(key)
		}
	}
}

func TestExtensionSourceDirectory(t *testing.T) {
	for _, tc := range []struct{ file, body, want string }{
		{"composer.json", `{"type":"php-ext","name":"demo/test","php-ext":{"extension-name":"ext-foo"}}`, "foo.c"},
		{"composer.json", `{"type":"library","name":"demo/test","php-ext":{"extension-name":"foo"}}`, ""},
		{"composer.json", `{"type":"php-ext","name":"demo/test","php-ext":{"extension-name":"../other"}}`, ""},
		{"package.xml", `<?xml version="1.0" encoding="ISO-8859-1"?><package><name>Demo</name><channel>pecl.php.net</channel><providesextension>Foo</providesextension><version><release>1.2</release></version></package>`, "foo.c"},
		{"package.xml", `<package><name>../other</name><channel>pecl.php.net</channel><version><release>1</release></version></package>`, ""},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.body), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := localPackage(dir)
		if tc.want == "" {
			if err == nil {
				t.Errorf("accepted %s", tc.body)
			}
		} else if err != nil || got != filepath.Join(dir, tc.want) {
			t.Error(got, err)
		}
	}
}
