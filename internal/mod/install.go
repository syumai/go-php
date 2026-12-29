package mod

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	php "github.com/syumai/go-php"
)

//go:embed install.php
var generateAutoload []byte

// Preserve the same public runtime API as a Composer-generated vendor tree.
// These files are fetched separately from the dependency solver.
var runtimeFiles = map[string]string{
	"src/Composer/Autoload/ClassLoader.php": "d4b2313e562edf942838ec316d983c1a3459ca67da3e5658e861200b0b3693c2",
	"src/Composer/InstalledVersions.php":    "1e4525198301d1ed1f87ac3df2a8555a6f139f8df30a703d0b775a61963c96e4",
	"LICENSE":                               "7855ac293067aebe7e51afdd23b9dea54b8be24187dbecc9b9142581c37f596c",
}

func unpack(data []byte, dest string) error {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	if len(z.File) == 0 {
		return fmt.Errorf("empty distribution")
	}
	prefix, _, ok := strings.Cut(z.File[0].Name, "/")
	if !ok || !fs.ValidPath(prefix) || prefix == "." {
		return fmt.Errorf("expected GitHub ZIP root")
	}
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, prefix+"/")
		if !ok {
			return fmt.Errorf("multiple ZIP roots")
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if !fs.ValidPath(name) || !filepath.IsLocal(name) || !f.Mode().IsRegular() {
			return fmt.Errorf("unsafe ZIP entry %q", name)
		}
		file := filepath.Join(dest, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		mode := os.FileMode(0644) | f.Mode().Perm()&0111
		out, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(out, r)
		r.Close()
		closeErr := out.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func installRuntime(ctx context.Context, cache, vendor string) error {
	for path, hash := range runtimeFiles {
		data, err := fetchComposerFile(ctx, cache, "runtime/"+hash, "https://raw.githubusercontent.com/composer/composer/"+composerVersion+"/"+path, func(b []byte) error {
			if fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
				return fmt.Errorf("runtime checksum mismatch")
			}
			return nil
		})
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(vendor, "composer", filepath.Base(path)), data, 0644); err != nil {
			return err
		}
	}
	return nil
}

// A manifest prevents reinstalling over edits, unrelated files or symlinks.
func treeHash(root string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root {
				fmt.Fprintf(h, "dir %q\n", strings.TrimPrefix(path, root))
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected file %s", path)
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if filepath.ToSlash(name) == "composer/.gphp" {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		sum := sha256.New()
		if _, err := io.Copy(sum, f); err != nil {
			return err
		}
		fmt.Fprintf(h, "%q %x\n", name, sum.Sum(nil))
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

// Never replace a vendor tree that was edited or created by another installer.
func checkVendor(dest string) (bool, error) {
	info, err := os.Lstat(dest)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() {
		return false, fmt.Errorf("vendor must be a directory, not a symlink or file")
	}
	entries, err := os.ReadDir(dest)
	if err != nil || len(entries) == 0 {
		return true, err
	}
	mark, err := os.ReadFile(filepath.Join(dest, "composer/.gphp"))
	if err != nil {
		return false, fmt.Errorf("existing vendor tree is unmanaged: move it aside or use gphp mod download --composer")
	}
	hash, err := treeHash(dest)
	if err != nil {
		return false, err
	}
	if string(mark) != hash {
		return false, fmt.Errorf("vendor has local changes: move it aside before reinstalling")
	}
	return true, nil
}

func installLocked(ctx context.Context, root, cache string, packages []lockedPackage, args []string) (int, error) {
	dest := filepath.Join(root, "vendor")
	manifest, err := os.ReadFile(filepath.Join(root, "composer.json"))
	if err != nil {
		return 1, err
	}
	var project struct {
		Config struct {
			Vendor string `json:"vendor-dir"`
			Bin    string `json:"bin-dir"`
		}
	}
	if err = json.Unmarshal(manifest, &project); err != nil {
		return 1, err
	}
	if project.Config.Vendor != "" && project.Config.Vendor != "vendor" || project.Config.Bin != "" && project.Config.Bin != "vendor/bin" {
		return 1, fmt.Errorf("custom vendor or bin directory requires --composer")
	}
	if _, err := checkVendor(dest); err != nil {
		return 1, err
	}
	dir, err := os.MkdirTemp(root, ".gphp-install-")
	if err != nil {
		return 1, err
	}
	defer func() {
		if dir != "" {
			os.RemoveAll(dir)
		}
	}()

	vendor := filepath.Join(dir, "vendor")
	if err = os.MkdirAll(filepath.Join(vendor, "composer"), 0755); err != nil {
		return 1, err
	}
	if err = installRuntime(ctx, cache, vendor); err != nil {
		return 1, err
	}
	if err = preparePackages(ctx, cache, vendor, packages, true); err != nil {
		return 1, err
	}
	if err = os.WriteFile(filepath.Join(dir, "install.php"), generateAutoload, 0600); err != nil {
		return 1, err
	}
	p, err := php.New(php.Config{Root: root, Stdout: os.Stdout, Stderr: os.Stderr, Env: []string{"GPHP_CLI=1"}})
	if err != nil {
		return 1, err
	}
	defer p.Close()
	err = p.RunFile(ctx, filepath.Base(dir)+"/install.php", args)
	if code, ok := php.ExitCode(err); ok {
		if code != 0 {
			return code, nil
		}
	} else if err != nil {
		return 1, err
	}
	if _, err = os.Stat(filepath.Join(vendor, "autoload.php")); err != nil {
		return 1, err
	}
	bins, err := os.ReadDir(filepath.Join(vendor, "bin"))
	if err != nil && !os.IsNotExist(err) {
		return 1, err
	}
	for _, bin := range bins {
		if err = os.Chmod(filepath.Join(vendor, "bin", bin.Name()), 0755); err != nil {
			return 1, err
		}
	}
	stamp, err := fingerprint(root)
	if err != nil {
		return 1, err
	}
	if err = os.WriteFile(filepath.Join(vendor, "composer", ".gphp-inputs"), stamp, 0644); err != nil {
		return 1, err
	}
	hash, err := treeHash(vendor)
	if err != nil {
		return 1, err
	}
	if err = os.WriteFile(filepath.Join(vendor, "composer", ".gphp"), []byte(hash), 0644); err != nil {
		return 1, err
	}
	exists, err := checkVendor(dest)
	if err != nil {
		return 1, err
	}
	backup := filepath.Join(dir, "old")
	if exists {
		if err = os.Rename(dest, backup); err != nil {
			return 1, err
		}
	}
	if err = os.Rename(vendor, dest); err != nil {
		if exists {
			if restore := os.Rename(backup, dest); restore != nil {
				dir = ""
				return 1, fmt.Errorf("restore original vendor from %s: %w", backup, restore)
			}
		}
		return 1, err
	}
	return 0, nil
}
