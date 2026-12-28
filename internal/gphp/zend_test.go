package gphp

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/syumai/go-php/internal/app"
)

func TestSelectExtensions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ds")
	if err := extensionCmd(t.Context(), []string{"build", "-o", dir, "pecl:ds@2.0.0"}); err != nil {
		t.Fatal(err)
	}
	s := app.Spec{ExtensionPaths: []string{"pecl:uuid", dir, "pecl:msgpack", "demo.c"}}
	if err := selectExtensions(&s); err != nil {
		t.Fatal(err)
	}
	if len(s.ZendModules) != 2 || s.ZendModules[0] != "ds" || s.ZendModules[1] != "msgpack" ||
		len(s.ExtensionPaths) != 2 || s.ExtensionPaths[0] != "pecl:uuid" || s.ExtensionPaths[1] != "demo.c" {
		t.Fatalf("%+v", s)
	}
	for _, args := range [][]string{
		{"run", "-pecl", "-m"}, {"build", "-ext", "pecl:ds@0.0.1"}, {"run", "-ext", dir, "-ext", "pecl:ds", "-m"},
		{"image", "build", "-ext", "pecl:lzf"}, {"run", "-ext", "pecl:ds,foo", "-m"},
	} {
		if code, err := Run(context.Background(), args); err == nil || code != 2 {
			t.Errorf("%q: %d %v", args, code, err)
		}
	}
}
