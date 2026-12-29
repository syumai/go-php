// Package oci builds scratch images from a prepared application directory.
package oci

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

func Build(ctx context.Context, temp, platform, tag, tarball string, push bool) error {
	const recipe = `FROM scratch
ARG TARGETARCH
COPY ${TARGETARCH}/app /app
COPY ${TARGETARCH}/THIRD-PARTY-NOTICES.txt /THIRD-PARTY-NOTICES.txt
USER 65532:65532
ENTRYPOINT ["/app"]
`
	if err := os.WriteFile(filepath.Join(temp, "Dockerfile"), []byte(recipe), 0600); err != nil {
		return err
	}
	docker := func(args ...string) error {
		cmd := exec.CommandContext(ctx, "docker", args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
	if err := docker("build", "--platform", platform, "-t", tag, temp); err != nil {
		return err
	}
	if tarball != "" {
		f, err := os.OpenFile(tarball, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, "docker", "save", tag)
		cmd.Stdout = f
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(tarball)
			return err
		}
	}
	if push {
		return docker("push", tag)
	}
	return nil
}
