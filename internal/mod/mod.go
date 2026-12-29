// Package mod manages gphp projects and their locked Packagist dependencies.
package mod

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Run(ctx context.Context, command string, args []string) (int, error) {
	switch command {
	case "clean":
		if len(args) != 1 || args[0] != "-modcache" {
			return 2, fmt.Errorf("expected clean -modcache")
		}
		dir, err := composerCache()
		if err != nil {
			return 1, err
		}
		for _, cache := range []string{dir, filepath.Join(filepath.Dir(dir), "extensions"), filepath.Join(filepath.Dir(dir), "native"), filepath.Join(filepath.Dir(dir), "runners")} {
			if err := os.RemoveAll(cache); err != nil {
				return 1, err
			}
		}
		return 0, nil
	case "get":
		specs := make([]string, len(args))
		for i, arg := range args {
			name, version, ok := strings.Cut(arg, "@")
			if ok && !strings.Contains(name, ":") {
				if version == "" {
					return 2, fmt.Errorf("missing version for %s", name)
				}
				arg = name
				if version != "latest" {
					arg += ":" + version
				}
			}
			specs[i] = arg
		}
		return resolve(ctx, "require", specs)
	case "mod":
		if len(args) > 0 && args[0] == "download" {
			return download(ctx, ".", args[1:])
		}
		if len(args) == 1 && args[0] == "tidy" {
			return resolve(ctx, "update", nil)
		}
		return 2, fmt.Errorf("expected mod tidy or mod download")
	}
	return 2, fmt.Errorf("unknown module command %q", command)
}

// Sync installs a locked project once. Never change an existing vendor tree,
// resolve new versions or run project scripts as a side effect of running PHP.
func Sync(ctx context.Context, root string) (int, error) {
	for _, file := range []string{"composer.json", "composer.lock"} {
		if _, err := os.Stat(filepath.Join(root, file)); err != nil {
			if os.IsNotExist(err) {
				return 0, nil
			}
			return 1, err
		}
	}
	if ok, err := vendorCurrent(root); err != nil {
		return 1, err
	} else if ok {
		return 0, nil
	}
	lock, err := lockProject(ctx, root)
	if err != nil {
		return 1, err
	}
	defer lock.Close()
	if ok, err := vendorCurrent(root); err != nil {
		return 1, err
	} else if ok {
		return 0, nil
	}
	return download(ctx, root, []string{"--locked"})
}
