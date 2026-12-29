package gphp

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Build a private project so Composer can index application classes without
// touching the developer's vendor tree or executing installation scripts.
func stageProduction(ctx context.Context, dir, dest, out string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	target, err := os.Stat(dest)
	if err != nil {
		return err
	}
	output, _ := filepath.Abs(out)
	return fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if name == "." {
			return nil
		}
		if name == "vendor" || filepath.Join(dir, name) == output || ignored(name, nil) && name != ".gphpignore" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		to := filepath.Join(dest, name)
		if d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			if os.SameFile(info, target) {
				return fmt.Errorf("temporary staging directory inside project")
			}
			return os.Mkdir(to, 0700)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported production source %s", name)
		}
		data, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, 0600)
	})
}
