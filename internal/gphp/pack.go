package gphp

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/syumai/go-php/internal/app"
)

func pack(ctx context.Context, dir, exclude, target string, spec app.Spec, inventory ...bool) error {
	report := func(kind, name string, size int64) {
		if len(inventory) > 0 && inventory[0] {
			fmt.Printf("%s\t%d\t%q\n", kind, size, name)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	var patterns []string
	ignore, err := root.ReadFile(".gphpignore")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for line := range strings.Lines(string(ignore)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, err := path.Match(line, ""); err != nil {
			return fmt.Errorf(".gphpignore: %s: %w", line, err)
		}
		patterns = append(patterns, line)
	}
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()
	archive, err := f.Stat()
	if err != nil {
		return err
	}
	z := zip.NewWriter(f)
	if err := z.SetComment(archiveMarker); err != nil {
		return err
	}
	// Keep notices with the application even after removing the extension directory.
	for i := range spec.ExtensionPaths {
		src := filepath.Join(filepath.Dir(target), fmt.Sprintf("ext%d", i), "THIRD_PARTY_NOTICES")
		notice, err := os.ReadFile(src)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		name := fmt.Sprintf("THIRD_PARTY_NOTICES.gphp-ext%d", i)
		if _, err := root.Stat(name); !os.IsNotExist(err) {
			return fmt.Errorf("reserved extension notice path %s", name)
		}
		report("notice", name, int64(len(notice)))
		out, err := z.Create(name)
		if err != nil {
			return err
		}
		if _, err = out.Write(notice); err != nil {
			return err
		}
	}
	var vendor []vendorEntry
	missing := map[string]bool{}
	if spec.Entry != "" {
		missing[spec.Entry] = true
	}
	for _, name := range spec.Tests {
		missing[name] = true
	}
	err = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if d.IsDir() {
			if _, err := root.Stat(filepath.Join(name, "gphp-extension.json")); err == nil {
				report("exclude", name, 0)
				return fs.SkipDir
			}
		}
		if name == exclude || ignored(name, patterns) {
			report("exclude", name, 0)
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			_, err = z.Create(name + "/")
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("cannot package non-regular file %q", name)
		}
		src, err := root.Open(filepath.FromSlash(name))
		if err != nil {
			return err
		}
		defer src.Close()
		info, err := src.Stat()
		if err != nil {
			return err
		}
		if os.SameFile(info, archive) {
			return fmt.Errorf("build directory inside application root: use a narrower -root or move TMPDIR")
		}
		report("file", name, info.Size())
		if strings.HasPrefix(name, "vendor/") {
			h := sha256.New()
			if _, err = io.Copy(h, src); err != nil {
				return err
			}
			vendor = append(vendor, vendorEntry{name, [32]byte(h.Sum(nil))})
			delete(missing, name)
			return nil
		}
		dst, err := z.Create(name)
		if err != nil {
			return err
		}
		delete(missing, name)
		_, err = io.Copy(dst, src)
		return err
	})
	if err != nil {
		return err
	}
	for name := range missing {
		return fmt.Errorf("missing or excluded script %s", name)
	}
	if err := packVendor(ctx, root, z, vendor); err != nil {
		return err
	}
	return z.Close()
}

func ignored(name string, patterns []string) bool {
	base := path.Base(name)
	switch base {
	case ".gphpignore", ".git", ".ssh", "node_modules", "auth.json":
		return true
	}
	if strings.HasPrefix(base, ".gphp-install-") || strings.HasPrefix(base, ".env") || strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") {
		return true
	}
	for _, pattern := range patterns {
		if ok, _ := path.Match(pattern, name); ok {
			return true
		}
	}
	return false
}
