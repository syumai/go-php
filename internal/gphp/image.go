package gphp

import (
	"bytes"
	"context"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/syumai/go-php/internal/app"
	"github.com/syumai/go-php/internal/oci"
)

// Only the Linux binary, notices and Dockerfile enter the Docker build context.
func imageBuild(ctx context.Context, root, tag, tarball, platform string, push bool, spec app.Spec) error {
	temp, err := os.MkdirTemp("", "gphp-image-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	if platform == "" {
		arch := os.Getenv("GOARCH")
		if arch == "" {
			arch = runtime.GOARCH
		}
		platform = "linux/" + arch
	}
	targets := strings.Split(platform, ",")
	if len(targets) > 1 && tarball != "" {
		return fmt.Errorf("-tarball requires one platform")
	}
	seen := map[string]bool{}
	for _, target := range targets {
		if seen[target] || target != "linux/amd64" && target != "linux/arm64" {
			return fmt.Errorf("unsupported or duplicate platform %q", target)
		}
		seen[target] = true
	}
	for _, target := range targets {
		arch := strings.TrimPrefix(target, "linux/")
		dir := filepath.Join(temp, arch)
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
		if err := build(ctx, root, filepath.Join(dir, "app"), spec, "GOOS=linux", "GOARCH="+arch); err != nil {
			return err
		}
		if err := checkStatic(filepath.Join(dir, "app")); err != nil {
			return err
		}
		var notices bytes.Buffer
		if err := licenses([]string{"-binary", filepath.Join(dir, "app")}, &notices); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "THIRD-PARTY-NOTICES.txt"), notices.Bytes(), 0644); err != nil {
			return err
		}
	}
	return oci.Build(ctx, temp, platform, tag, tarball, push)
}

func checkStatic(name string) error {
	f, err := elf.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, prog := range f.Progs {
		if prog.Type == elf.PT_INTERP {
			return fmt.Errorf("scratch image cannot supply a dynamic loader")
		}
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		return err
	}
	if len(libs) > 0 {
		return fmt.Errorf("scratch image cannot supply %v", libs)
	}
	return nil
}
