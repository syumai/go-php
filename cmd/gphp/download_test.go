package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func distFixture(t *testing.T, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("<?php")); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestComposerArchive(t *testing.T) {
	for _, name := range []string{"../file", "/absolute", "pkg/../../bad", "pkg\\bad"} {
		if checkArchive(distFixture(t, name), "") == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if checkArchive(distFixture(t, "pkg/index.php"), "invalid") == nil {
		t.Error("ignored lockfile checksum")
	}
	p := lockedPackage{Name: "vendor/name"}
	p.Dist.Type = "zip"
	p.Dist.URL = "https://api.github.com/repos/vendor/name/zipball/" + strings.Repeat("a", 40)
	key, url, err := p.archive()
	if err != nil || url != "https://codeload.github.com/vendor/name/legacy.zip/"+strings.Repeat("a", 40) {
		t.Fatal(key, url, err)
	}
	cache, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(cache, key)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	data := distFixture(t, "pkg/index.php")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := preparePackages(context.Background(), cache, dir, []lockedPackage{p, {Type: "metapackage"}}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "files", key))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal("missing Composer cache entry", err)
	}
	p.Name = "../escape"
	if _, _, err := p.archive(); err == nil {
		t.Error("accepted invalid package name")
	}
}

func TestDownloadWithoutComposer(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, in := range []string{"", "{}", "bad json"} {
		if in != "" {
			if err := os.WriteFile("composer.lock", []byte(in), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := run([]string{"mod", "download"}); err == nil {
			t.Fatalf("accepted %q", in)
		}
	}
}

func TestComposerInstall(t *testing.T) {
	if os.Getenv("GPHP_TEST_COMPOSER") == "" {
		t.Skip("set GPHP_TEST_COMPOSER=1 to download Composer and psr/log")
	}
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	const ref = "f16e1d5863e37f8d8c2a01719f5b34baa2b714d3"
	files := map[string]string{
		"composer.json": `{"name":"app/test","require":{"psr/log":"3.0.2"},"autoload":{"psr-4":{"Demo\\":"app/"}},"config":{"optimize-autoloader":true},"scripts":{"post-install-cmd":"exit 42"}}`,
		"composer.lock": fmt.Sprintf(`{"content-hash":"3755e5914c1e56541b54587120ac90a6","packages":[{"name":"psr/log","version":"3.0.2","dist":{"type":"zip","url":"https://api.github.com/repos/php-fig/log/zipball/%s","reference":"%s"},"autoload":{"psr-4":{"Psr\\Log\\":"src/"}}}],"packages-dev":[{"name":"unsupported/dev","version":"1.0.0"}],"plugin-api-version":"2.6.0"}`, ref, ref),
	}
	if err := os.Mkdir("app", 0755); err != nil {
		t.Fatal(err)
	}
	files["app/Probe.php"] = `<?php namespace Demo; class Probe {}`
	for file, content := range files {
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if code, err := run([]string{"mod", "download", "--no-dev"}); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	if code, err := run([]string{"run", "-r", `$loader = require 'vendor/autoload.php'; if (!isset($loader->getClassMap()[Demo\Probe::class])) exit(3); new Psr\Log\NullLogger();`}); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	source, err := os.ReadFile("vendor/composer/autoload_static.php")
	if err != nil || !bytes.Contains(source, []byte("__DIR__ . '/../..' . '/app/Probe.php'")) {
		t.Fatalf("application classmap is not relocatable: %v", err)
	}
}
