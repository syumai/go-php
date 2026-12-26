package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/syumai/go-php/internal/app"
)

// Only the Linux binary and Dockerfile enter the Docker build context.
func imageBuild(root, tag string, push bool, spec app.Spec) error {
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
	if err := build(root, filepath.Join(temp, "app"), spec, "GOOS=linux", "GOARCH="+arch); err != nil {
		return err
	}
	const recipe = `FROM scratch
COPY app /app
USER 65532:65532
ENTRYPOINT ["/app"]
`
	if err := os.WriteFile(filepath.Join(temp, "Dockerfile"), []byte(recipe), 0600); err != nil {
		return err
	}
	docker := func(args ...string) error {
		cmd := exec.Command("docker", args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
	if err := docker("build", "--platform", "linux/"+arch, "-t", tag, temp); err != nil {
		return err
	}
	if push {
		return docker("push", tag)
	}
	return nil
}
