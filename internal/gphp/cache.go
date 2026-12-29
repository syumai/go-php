package gphp

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Include generated sources and object contents, including relative names.
// A disk runner's project path, script and arguments live outside this tree.
func cachePath(kind, dir string, inputs ...string) (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%q", append(inputs, runtime.GOOS, runtime.GOARCH))
	err = filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fs.ErrInvalid
		}
		b, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%q %x", name[len(dir):], sha256.Sum256(b))
		return nil
	})
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "gphp", kind, fmt.Sprintf("%x", h.Sum(nil))), nil
}

// Only pinned recipes have a closed set of source inputs. User supplied C
// may include arbitrary project headers, so compile it on every invocation.
func packageCache(ctx context.Context, work, mode, digest string) (string, error) {
	cc := os.Getenv("CC")
	if cc == "" {
		cc = "cc"
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	tools := []string{cc, "ld"}
	if runtime.GOOS == "linux" && mode == "link" {
		tools = append(tools, "objcopy")
	}
	keys := []string{mode, "sdk3", digest}
	for _, tool := range append(tools, exe) {
		path, err := exec.LookPath(tool)
		if err != nil {
			return "", err
		}
		st, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		keys = append(keys, path, st.ModTime().String(), fmt.Sprint(st.Size()))
	}
	for _, k := range []string{"SDKROOT", "CPATH", "C_INCLUDE_PATH", "MACOSX_DEPLOYMENT_TARGET", "LIBRARY_PATH", "DEVELOPER_DIR"} {
		if os.Getenv(k) != "" {
			return "", fs.ErrInvalid
		}
	}
	// Preprocess from a stable relative path so temporary build directories
	// do not invalidate the cache. Include macros from transitive system headers.
	cmd := exec.CommandContext(ctx, cc, "-E", "-dD", "-P", "-x", "c", "include/php.h")
	cmd.Dir = work
	headers, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return cachePath("native", work, append(keys, fmt.Sprintf("%x", sha256.Sum256(headers)))...)
}

func publishPackage(dst, key string) {
	if key == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(key), 0700); err != nil {
		return
	}
	stage, err := os.MkdirTemp(filepath.Dir(key), ".build-")
	if err != nil {
		return
	}
	defer os.RemoveAll(stage)
	if os.CopyFS(stage, os.DirFS(dst)) == nil {
		_ = os.Rename(stage, key)
	}
}

func installRunner(src, dst string) error {
	if err := os.Link(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0700)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}
