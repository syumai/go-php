package gphp

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/syumai/go-php/internal/download"
)

// PIE URLs are the Packagist dist archives for these php-ext releases.
// Pin both the revision and the archive before handing any file to cc.
type nativeRelease struct {
	name, version, url, digest string
}

var nativeReleases = map[string]nativeRelease{
	"pecl:stem":     {"stem", "1.5.1", "https://pecl.php.net/get/stem-1.5.1.tgz", "a5760add5300606219c31537fcd43bc858aa89539f1cd635a2e7b7523416f225"},
	"pecl:base58":   {"base58", "1.0.2", "https://pecl.php.net/get/base58-1.0.2.tgz", "287790ff603f4e5d75a9104e263e29b476b85906d04ae8b7220d637b051c7393"},
	"pecl:lzf":      {"lzf", "1.7.1", "https://pecl.php.net/get/LZF-1.7.1.tgz", "ec84ffdf47c19f334452e7c420a8e316ca9d93a31c489d1f4ba6953c331a4f4e"},
	"pecl:uuid":     {"uuid", "1.3.0", "https://pecl.php.net/get/uuid-1.3.0.tgz", "b7af055e2c409622f8c5e6242d1c526c00e011a93c39b10ca28040b908da3f37"},
	"pie:pecl/lzf":  {"lzf", "1.7.1", "https://api.github.com/repos/php/pecl-file_formats-lzf/zipball/a5969d1b791598ff154e3a3700e7003b626ec4f5", "552b3ecab258e061e33b543ec06264a5f94c7ec9ce8416dc2c727480c22bfcae"},
	"pie:pecl/uuid": {"uuid", "1.3.0", "https://api.github.com/repos/php/pecl-networking-uuid/zipball/9e982c5af30caf875349a37bd01c93e8e3f99d2e", "0a5784fa062b544b133d502ea45b514d7e26cfa897e1d44f3a24e20a32f3c985"},
}

func packageSpec(s string) bool { return strings.HasPrefix(s, "pecl:") || strings.HasPrefix(s, "pie:") }

func lookupRelease(s string) (nativeRelease, error) {
	key, v, pinned := strings.Cut(s, "@")
	r, ok := nativeReleases[strings.ToLower(key)]
	if !ok {
		return r, fmt.Errorf("unsupported native package %q (see gphp ext list)", key)
	}
	if pinned && v != r.version {
		return r, fmt.Errorf("%s: supported version is %s", key, r.version)
	}
	return r, nil
}

func (r nativeRelease) download(ctx context.Context) ([]byte, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	// Keep pinned sources alongside the other gphp module downloads.
	return download.Fetch(ctx, filepath.Join(dir, "gphp", "extensions"), r.digest, r.url, 2<<20, r.verify)
}

func (r nativeRelease) verify(data []byte) error {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != r.digest {
		return fmt.Errorf("archive checksum mismatch for %s", r.url)
	}
	return nil
}

// Only copy the files used by this recipe. Never run a package's install scripts.
func (r nativeRelease) extract(data []byte, dir string) error {
	if err := r.verify(data); err != nil {
		return err
	}
	files := map[string]bool{r.name + ".c": true, "php_" + r.name + ".h": true, r.name + "_arginfo.h": true, "LICENSE": true, "CREDITS": true}
	if r.name == "stem" {
		delete(files, "stem_arginfo.h")
		delete(files, "LICENSE")
		for _, name := range []string{"COPYING", "api.c", "api.h", "header.h", "utilities.c", "porter.c", "porter.h"} {
			files[name] = true
		}
	}
	if r.name == "base58" {
		delete(files, "base58_arginfo.h")
		files["lib/libbase58.c"] = true
		files["lib/libbase58.h"] = true
	}
	if r.name == "lzf" {
		for _, name := range []string{"lzf.h", "lzfP.h", "lzf_c.c", "lzf_d.c", "LICENSE"} {
			files["lib/"+name] = true
		}
	}
	copyFile := func(path string, src io.Reader) error {
		_, name, _ := strings.Cut(path, "/")
		if !files[name] {
			return nil
		}
		b, err := io.ReadAll(src)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		delete(files, name)
		return os.WriteFile(target, b, 0600)
	}
	if strings.HasSuffix(r.url, ".tgz") {
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return err
		}
		defer gz.Close()
		manifest := false
		t := tar.NewReader(gz)
		for {
			h, err := t.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if h.Name == "package.xml" {
				b, err := io.ReadAll(t)
				if err != nil {
					return err
				}
				name, v, err := peclMetadata(b)
				if err != nil || name != r.name || v != r.version {
					return fmt.Errorf("unexpected PECL metadata for %s", r.name)
				}
				manifest = true
				continue
			}
			if h.Typeflag == tar.TypeReg {
				if err := copyFile(h.Name, t); err != nil {
					return err
				}
			}
		}
		if !manifest {
			return fmt.Errorf("missing package.xml for %s", r.name)
		}
	} else {
		files["composer.json"] = true
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return err
		}
		for _, f := range z.File {
			if !f.Mode().IsRegular() {
				continue
			}
			in, err := f.Open()
			if err != nil {
				return err
			}
			err = copyFile(f.Name, in)
			in.Close()
			if err != nil {
				return err
			}
		}
		b, err := os.ReadFile(filepath.Join(dir, "composer.json"))
		if err != nil {
			return err
		}
		name, pkg, err := pieMetadata(b)
		if err != nil || pkg != "pecl/"+r.name || name != r.name {
			return fmt.Errorf("unexpected PIE metadata for %s", r.name)
		}
	}
	for f := range files {
		return fmt.Errorf("missing %s in %s", f, r.url)
	}
	return nil
}

func (r nativeRelease) prepare(ctx context.Context, work, dst string) error {
	data, err := r.download(ctx)
	if err != nil {
		return err
	}
	if err = r.extract(data, work); err != nil {
		return err
	}
	header, err := adapters.ReadFile("adapters/package.h")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(work, "package.h"), header, 0600); err != nil {
		return err
	}
	for _, name := range []string{"zend_exceptions.h", "php_ini.h", "ext/standard/info.h", "Zend/zend_extensions.h", "SAPI.h"} {
		file := filepath.Join(work, "include", name)
		if err = os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(file, nil, 0600); err != nil {
			return err
		}
	}
	notices := []byte(fmt.Sprintf("%s %s\n%s\nSHA256 %s\n", r.name, r.version, r.url, r.digest))
	if r.name == "base58" {
		notices = append(notices, []byte("libbase58 copyright 2012-2014 Luke Dashjr, MIT License (terms below)\n")...)
	}
	names := []string{"LICENSE", "CREDITS"}
	if r.name == "stem" {
		names[0] = "COPYING"
		// COPYING references the Snowball terms by URL.
		license, err := adapters.ReadFile("adapters/snowball.txt")
		if err != nil {
			return err
		}
		notices = fmt.Appendf(notices, "\n===== https://snowballstem.org/license.html =====\n%s\n", license)
	}
	if r.name == "lzf" {
		names = append(names, "lib/LICENSE")
	}
	for _, f := range names {
		b, err := os.ReadFile(filepath.Join(work, f))
		if err != nil {
			return err
		}
		notices = fmt.Appendf(notices, "\n===== %s =====\n%s\n", f, b)
	}
	return os.WriteFile(filepath.Join(dst, "THIRD_PARTY_NOTICES"), notices, 0644)
}

var extensionName = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")

func pieMetadata(data []byte) (string, string, error) {
	var pkg struct {
		Name, Type string
		Ext        struct {
			Name string `json:"extension-name"`
		} `json:"php-ext"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", "", err
	}
	name := strings.TrimPrefix(pkg.Ext.Name, "ext-")
	if pkg.Type != "php-ext" || !extensionName.MatchString(name) || !strings.Contains(pkg.Name, "/") {
		return "", "", fmt.Errorf("expected a PIE php-ext package with php-ext.extension-name")
	}
	return name, pkg.Name, nil
}

func peclMetadata(data []byte) (string, string, error) {
	var pkg struct {
		XMLName  xml.Name `xml:"package"`
		Name     string   `xml:"name"`
		Channel  string   `xml:"channel"`
		Version  string   `xml:"version>release"`
		Provides string   `xml:"providesextension"`
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = func(charset string, r io.Reader) (io.Reader, error) {
		if !strings.EqualFold(charset, "iso-8859-1") {
			return nil, fmt.Errorf("unsupported package.xml encoding %s", charset)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		var text strings.Builder
		for _, c := range b {
			text.WriteRune(rune(c))
		}
		return strings.NewReader(text.String()), nil
	}
	if err := decoder.Decode(&pkg); err != nil {
		return "", "", err
	}
	name := strings.ToLower(pkg.Name)
	if pkg.Provides != "" {
		name = strings.ToLower(pkg.Provides)
	}
	if pkg.Channel != "pecl.php.net" || !extensionName.MatchString(name) || pkg.Version == "" {
		return "", "", fmt.Errorf("expected PECL package.xml with a release version")
	}
	return name, pkg.Version, nil
}

// Local packages use the same trusted single-translation-unit SDK as .c files.
func localPackage(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "composer.json"))
	var name string
	if os.IsNotExist(err) {
		data, err = os.ReadFile(filepath.Join(dir, "package.xml"))
		if err == nil {
			name, _, err = peclMetadata(data)
		}
	} else if err == nil {
		name, _, err = pieMetadata(data)
	}
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".c"), nil
}
