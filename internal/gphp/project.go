package gphp

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/syumai/go-php/internal/app"
)

// resolveProject gives disk execution, binary builds and OCI builds the same
// mount and slash-separated entry points. It never installs dependencies.
func resolveProject(root string, spec *app.Spec, args []string) (string, []string, error) {
	if spec.Test {
		if root == "" {
			root = "."
		}
		if len(args) == 0 {
			args = []string{"tests"}
		}
		var err error
		root, err = filepath.Abs(root)
		if err != nil {
			return "", nil, err
		}
		spec.Tests, err = app.Discover(os.DirFS(root), args)
		if err != nil {
			return "", nil, err
		}
		args = nil
	} else {
		if len(args) == 0 {
			return "", nil, fmt.Errorf("missing PHP script")
		}
		entry, err := filepath.Abs(args[0])
		if err != nil {
			return "", nil, err
		}
		if root == "" {
			root = projectDir(entry)
		}
		root, err = filepath.Abs(root)
		if err != nil {
			return "", nil, err
		}
		name, err := filepath.Rel(root, entry)
		if err != nil || !filepath.IsLocal(name) {
			return "", nil, fmt.Errorf("script outside application root")
		}
		if info, err := os.Stat(entry); err != nil || !info.Mode().IsRegular() {
			return "", nil, fmt.Errorf("invalid script %s", entry)
		}
		spec.Entry = filepath.ToSlash(name)
		args = args[1:]
	}
	return root, args, nil
}

func projectDir(entry string) string {
	start := filepath.Dir(entry)
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "composer.json")); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil || dir == filepath.Dir(dir) {
			break
		}
	}
	if filepath.Base(start) == "public" {
		return filepath.Dir(start)
	}
	return start
}
