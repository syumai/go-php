package gphp

import (
	"archive/zip"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/syumai/go-php/internal/app"
)

func TestPack(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(t.TempDir(), "app.zip")
	spec := app.Spec{Entry: "public/index.php"}
	files := map[string]string{"public/index.php": "Hello", "vendor/autoload.php": "autoload", "data/config.json": "{}", "auth.json": "secret", ".env.prod": "secret", "cache/result": "stale", ".git/config": "local", "app": "old", ".gphpignore": "# custom\ncache\ndata/*.json\n"}
	for name, content := range files {
		dest := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := pack(t.Context(), root, "app", archive, spec); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for name, content := range files {
		b, err := fs.ReadFile(z, name)
		if name == spec.Entry || name == "vendor/autoload.php" {
			if err != nil || string(b) != content {
				t.Error(name, err)
			}
		} else if !os.IsNotExist(err) {
			t.Errorf("expected %s to be excluded: %v", name, err)
		}
	}
}

func TestBuildProtectsFiles(t *testing.T) {
	root := t.TempDir()
	script := filepath.Join(root, "index.php")
	if err := os.WriteFile(script, []byte("source"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := build(t.Context(), root, script, app.Spec{Entry: "index.php"}); err == nil {
		t.Fatal("overwrote entry script")
	}
	if err := os.Symlink(script, filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	if err := pack(t.Context(), root, "", filepath.Join(t.TempDir(), "app.zip"), app.Spec{Entry: "index.php"}); err == nil {
		t.Fatal("followed symlink")
	}
}

func TestPackCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := pack(ctx, t.TempDir(), "", filepath.Join(t.TempDir(), "app.zip"), app.Spec{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
