package gphp

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/syumai/go-php/internal/app"
	"github.com/syumai/go-php/internal/oci"
)

// Only the Linux binary, notices and Dockerfile enter the Docker build context.
func imageBuild(ctx context.Context, root, tag, tarball string, push bool, spec app.Spec) error {
	temp, err := os.MkdirTemp("", "gphp-image-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	arch := os.Getenv("GOARCH")
	if arch == "" {
		arch = runtime.GOARCH
	}
	if arch != "amd64" && arch != "arm64" {
		return fmt.Errorf("unsupported image architecture %s", arch)
	}
	if err := build(ctx, root, filepath.Join(temp, "app"), spec, "GOOS=linux", "GOARCH="+arch); err != nil {
		return err
	}
	var notices bytes.Buffer
	if err := licenses([]string{"-binary", filepath.Join(temp, "app")}, &notices); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(temp, "THIRD-PARTY-NOTICES.txt"), notices.Bytes(), 0644); err != nil {
		return err
	}
	return oci.Build(ctx, temp, arch, tag, tarball, push)
}
