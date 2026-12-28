package gphp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownloadWithoutComposer(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, in := range []string{"", "{}", "bad json"} {
		if in != "" {
			if err := os.WriteFile("composer.lock", []byte(in), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Run(t.Context(), []string{"mod", "download"}); err == nil {
			t.Fatalf("accepted %q", in)
		}
	}
}

func TestComposerInstall(t *testing.T) {
	if os.Getenv("GPHP_TEST_COMPOSER") == "" {
		t.Skip("set GPHP_TEST_COMPOSER=1 to download autoload files and psr/log")
	}
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	home := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(key, home)
	}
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
	if code, err := Run(t.Context(), []string{"mod", "download", "--no-dev"}); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	if code, err := Run(t.Context(), []string{"run", "-r", `$loader = require 'vendor/autoload.php'; if (!isset($loader->getClassMap()[Demo\Probe::class])) exit(3); new Psr\Log\NullLogger();`}); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	if err := os.MkdirAll("nested/public", 0755); err != nil {
		t.Fatal(err)
	}
	for file, content := range map[string]string{
		"composer.json":    files["composer.json"],
		"composer.lock":    strings.Replace(files["composer.lock"], `[{"name":"unsupported/dev","version":"1.0.0"}]`, "[]", 1),
		"public/index.php": `<?php require __DIR__.'/../vendor/autoload.php'; new Psr\Log\NullLogger();`,
	} {
		if err := os.WriteFile(filepath.Join("nested", file), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if code, err := Run(t.Context(), []string{"run", "nested/public/index.php"}); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	if _, err := os.Stat("nested/vendor/autoload.php"); err != nil {
		t.Fatal(err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if files, err := filepath.Glob(filepath.Join(cache, "gphp", "composer", "*.phar")); err != nil || len(files) > 0 {
		t.Fatal("locked install fetched a PHAR", files, err)
	}
	source, err := os.ReadFile("vendor/composer/autoload_classmap.php")
	if err != nil || !bytes.Contains(source, []byte("__DIR__ . '/../..' . '/app/Probe.php'")) {
		t.Fatalf("application classmap is not relocatable: %v", err)
	}
}

func TestResolvePackagist(t *testing.T) {
	if os.Getenv("GPHP_TEST_COMPOSER") == "" {
		t.Skip("requires Packagist metadata")
	}
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, args := range [][]string{{"get", "psr/log@3.0.2"}, {"mod", "tidy"}, {"run", "-r", `require 'vendor/autoload.php'; new Psr\Log\NullLogger();`}} {
		if code, err := Run(t.Context(), args); err != nil || code != 0 {
			t.Fatal(args, code, err)
		}
	}
	if err := os.WriteFile("vendor/custom.php", []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(t.Context(), []string{"mod", "download"}); err == nil {
		t.Fatal("ignored local changes")
	}
	if b, err := os.ReadFile("vendor/custom.php"); err != nil || string(b) != "local" {
		t.Fatal("lost local changes")
	}
	// Exercise the optional Composer installer against the same resolved lock.
	if err := os.Rename("vendor", "previous"); err != nil {
		t.Fatal(err)
	}
	if code, err := Run(t.Context(), []string{"mod", "download", "--locked", "--composer"}); err != nil || code != 0 {
		t.Fatal(code, err)
	}
	if code, err := Run(t.Context(), []string{"run", "-r", `require 'vendor/autoload.php'; new Psr\Log\NullLogger();`}); err != nil || code != 0 {
		t.Fatal(code, err)
	}
}
