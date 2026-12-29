package gphp

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/syumai/go-php/internal/app"
)

func TestLicenseArchive(t *testing.T) {
	dir := t.TempDir()
	const installed = `{"packages":[{"name":"demo/used","license":["MIT"],"install-path":"../demo/used"},{"name":"demo/missing"},{"name":"demo/dev"}]}`
	for name, body := range map[string]string{
		".gphpignore":                    "vendor/demo/dev",
		"LICENSE":                        "app terms",
		"vendor/composer/installed.json": installed,
		"vendor/demo/used/LICENSE.md":    "used terms",
		"vendor/demo/used/NOTICE":        "attribution",
		"vendor/demo/dev/LICENSE":        "excluded terms",
		"vendor/demo/missing/main.php":   "<?php",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(t.TempDir(), "app.zip")
	if err := pack(t.Context(), dir, "", target, app.Spec{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	z, err := embeddedArchive(append(append([]byte("binary prefix"), data...), []byte("suffix "+archiveMarker)...))
	if err != nil {
		t.Fatal(err)
	}
	var r noticeReport
	if err := r.application(z); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"app terms", "used terms", "attribution", "MIT", "demo/missing"} {
		if !strings.Contains(r.String(), want) {
			t.Fatal(want, r.String())
		}
	}
	if strings.Contains(r.String(), "demo/dev") || strings.Contains(r.String(), "excluded terms") || len(r.issues) != 2 {
		t.Fatal(r.String(), r.issues)
	}
	if _, err := embeddedArchive([]byte("unknown")); err == nil {
		t.Fatal("accepted invalid archive")
	}
}

func TestModuleNotices(t *testing.T) {
	cache := t.TempDir()
	dir := filepath.Join(cache, "example.org", "!foo@v1.2.3")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "COPYING"), []byte("module terms"), 0644); err != nil {
		t.Fatal(err)
	}
	var r noticeReport
	for _, name := range []string{"example.org/Foo", "../../escape", "example.org/missing"} {
		if err := r.goModule(cache, &debug.Module{Path: name, Version: "v1.2.3"}); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.issues) != 2 || !strings.Contains(r.String(), "module terms") {
		t.Fatal(r.String(), r.issues)
	}
}

func TestInvalidComposerMetadata(t *testing.T) {
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	f, err := w.Create("vendor/composer/installed.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("!")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data.Bytes()), int64(data.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if err := new(noticeReport).application(z); err == nil {
		t.Fatal("ignored malformed package metadata")
	}
}

func TestSameRuntime(t *testing.T) {
	m := debug.Module{Path: runtimeModule, Version: "v0.1.0", Sum: "h1:example"}
	info := &debug.BuildInfo{Deps: []*debug.Module{&m}}
	target := m
	if !sameRuntime(info, &target) {
		t.Fatal("rejected matching translation")
	}
	target.Version = "v0.2.0"
	if sameRuntime(info, &target) {
		t.Fatal("accepted another translation")
	}
	target = m
	target.Replace = &debug.Module{Path: "../phpwasm2go"}
	if sameRuntime(info, &target) {
		t.Fatal("accepted local replacement")
	}
}
