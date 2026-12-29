package mod

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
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
	if err := preparePackages(context.Background(), cache, dir, []lockedPackage{p, {Type: "metapackage"}}, false); err != nil {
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

func TestUnpackDistribution(t *testing.T) {
	for _, name := range []string{"../file", "pkg/../../file", "no-root"} {
		data := distFixture(t, name)
		if err := unpack(data, t.TempDir()); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	root := t.TempDir()
	if err := unpack(distFixture(t, "pkg/src/demo.php"), root); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "src", "demo.php")); err != nil || string(data) != "<?php" {
		t.Fatal(err, string(data))
	}
}

func TestPrivateModuleCache(t *testing.T) {
	t.Chdir(t.TempDir())
	home := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(key, home)
	}
	t.Setenv("PATH", "")
	cache, err := composerCache()
	if err != nil || !strings.HasPrefix(cache, home+string(os.PathSeparator)) {
		t.Fatal(cache, err)
	}
	for _, dir := range []string{cache, filepath.Join(home, "composer")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if code, err := Run(t.Context(), "clean", []string{"-modcache"}); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatal("gphp cache still exists")
	}
	if _, err := os.Stat(filepath.Join(home, "composer")); err != nil {
		t.Fatal(err)
	}
}

func TestComposerSuiteVersion(t *testing.T) {
	data, err := os.ReadFile("../../compatibility/tools/composer.lock")
	if err != nil {
		t.Fatal(err)
	}
	var lock struct {
		Packages []struct{ Name, Version string }
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		t.Fatal(err)
	}
	for _, pkg := range lock.Packages {
		if pkg.Name == "composer/composer" && pkg.Version == composerVersion {
			return
		}
	}
	t.Fatalf("update compatibility/tools to test Composer %s", composerVersion)
}

func TestStaleVendor(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"composer.json", "composer.lock"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, "vendor", "composer")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	stamp, err := fingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, ".gphp-inputs"), stamp, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Sync(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "composer.lock"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Sync(t.Context(), root); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatal(err)
	}
}

func TestCachedExtractionIsolation(t *testing.T) {
	cache := t.TempDir()
	data := distFixture(t, "project/file.php")
	for range 2 {
		dest := t.TempDir()
		if err := unpackCached(cache, data, dest); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dest, "file.php")
		if b, err := os.ReadFile(path); err != nil || string(b) != "<?php" {
			t.Fatal(string(b), err)
		}
		if err := os.WriteFile(path, []byte("changed"), 0644); err != nil {
			t.Fatal(err)
		}
	}
}
