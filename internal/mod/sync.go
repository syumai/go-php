package mod

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Lock the directory itself. No marker survives an interrupted installation.
func lockProject(ctx context.Context, root string) (*os.File, error) {
	f, err := os.Open(root)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			f.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-time.After(40 * time.Millisecond):
		}
	}
}

func fingerprint(root string) ([]byte, error) {
	h := sha256.New()
	for _, file := range []string{"composer.json", "composer.lock"} {
		b, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(h, "%x", sha256.Sum256(b))
	}
	return fmt.Appendf(nil, "%x", h.Sum(nil)), nil
}

func vendorCurrent(root string) (bool, error) {
	dir := filepath.Join(root, "vendor")
	if _, err := os.Lstat(dir); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	stamp, err := os.ReadFile(filepath.Join(dir, "composer", ".gphp-inputs"))
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	want, err := fingerprint(root)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(stamp, want) {
		return false, fmt.Errorf("vendor is stale after a Composer input change, run gphp mod download --locked or use -no-sync")
	}
	return true, nil
}

// Production installs only the locked runtime dependencies in a staged project.
func Production(ctx context.Context, dir string) (int, error) {
	return download(ctx, dir, []string{"--locked", "--no-dev"})
}
