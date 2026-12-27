package internal

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/syumai/go-php/internal/internal/wasm2go/base"
)

// PHP's WASI libc has no default temporary directory. Keep scratch files
// private to the interpreter without writing into a mounted app or image.
func withTempDir(app base.FS, env []string) (base.FS, []string, error) {
	var tmp string
	cli := false
	for _, entry := range env {
		if entry == "GPHP_CLI=1" {
			cli = true
		}
		if dir, ok := strings.CutPrefix(entry, "TMPDIR="); ok {
			tmp = dir
		}
	}
	if tmp != "" && tmp != "/tmp" && tmp != "/tmp/" {
		// gphp inherits host paths such as macOS /var/folders/... that
		// usually do not exist under the guest root.
		if !cli {
			return app, env, nil
		}
		if _, err := app.Stat(strings.TrimPrefix(tmp, "/")); !errors.Is(err, fs.ErrNotExist) {
			return app, env, nil
		}
		tmp = ""
	}
	if tmp == "" {
		copyEnv := make([]string, 0, len(env)+1)
		for _, entry := range env {
			if !strings.HasPrefix(entry, "TMPDIR=") {
				copyEnv = append(copyEnv, entry)
			}
		}
		env = append(copyEnv, "TMPDIR=/tmp")
	}
	// Never shadow a directory, regular file or symlink supplied by the app.
	if _, err := app.Lstat("tmp"); !errors.Is(err, fs.ErrNotExist) {
		return app, env, nil
	}
	if mem, ok := app.(*base.MemFS); ok {
		return app, env, mem.Mkdir("tmp", 0700)
	}
	tmpFS := base.NewMemFS()
	if err := tmpFS.Mkdir("tmp", 0700); err != nil {
		return app, env, err
	}
	return &tempMount{FS: app, tmp: tmpFS}, env, nil
}

type tempMount struct {
	base.FS
	tmp *base.MemFS
}

func (m *tempMount) target(name string) base.FS {
	p := path.Clean("/" + name)
	if p == "/tmp" || strings.HasPrefix(p, "/tmp/") {
		return m.tmp
	}
	return m.FS
}

func (m *tempMount) OpenFile(name string, flag int, perm os.FileMode) (base.File, error) {
	f, err := m.target(name).OpenFile(name, flag, perm)
	if err == nil && path.Clean("/"+name) == "/" {
		info, err := m.tmp.Stat("tmp")
		if err != nil {
			f.Close()
			return nil, err
		}
		return &tempListing{File: f, entry: fs.FileInfoToDirEntry(info)}, nil
	}
	return f, err
}

type tempListing struct {
	base.File
	entry fs.DirEntry
}

func (d *tempListing) ReadDir(n int) ([]os.DirEntry, error) {
	if d.entry == nil {
		return d.File.ReadDir(n)
	}
	first := d.entry
	d.entry = nil
	if n == 1 {
		return []os.DirEntry{first}, nil
	}
	if n > 1 {
		n--
	}
	rest, err := d.File.ReadDir(n)
	if err == io.EOF {
		err = nil
	}
	return append([]os.DirEntry{first}, rest...), err
}

func (m *tempMount) Stat(n string) (os.FileInfo, error)      { return m.target(n).Stat(n) }
func (m *tempMount) Lstat(n string) (os.FileInfo, error)     { return m.target(n).Lstat(n) }
func (m *tempMount) Mkdir(n string, p os.FileMode) error     { return m.target(n).Mkdir(n, p) }
func (m *tempMount) Chmod(n string, p os.FileMode) error     { return m.target(n).Chmod(n, p) }
func (m *tempMount) Chown(n string, u, g int) error          { return m.target(n).Chown(n, u, g) }
func (m *tempMount) Lchown(n string, u, g int) error         { return m.target(n).Lchown(n, u, g) }
func (m *tempMount) Chtimes(n string, a, b time.Time) error  { return m.target(n).Chtimes(n, a, b) }
func (m *tempMount) Lchtimes(n string, a, b time.Time) error { return m.target(n).Lchtimes(n, a, b) }
func (m *tempMount) Unlink(n string) error                   { return m.target(n).Unlink(n) }
func (m *tempMount) Rmdir(n string) error {
	if path.Clean("/"+n) == "/tmp" {
		return fs.ErrPermission
	}
	return m.target(n).Rmdir(n)
}
func (m *tempMount) Rename(a, b string) error {
	if path.Clean("/"+a) == "/tmp" || path.Clean("/"+b) == "/tmp" {
		return fs.ErrPermission
	}
	if (m.target(a) == m.tmp) != (m.target(b) == m.tmp) {
		return syscall.EXDEV
	}
	return m.target(a).Rename(a, b)
}
func (m *tempMount) Link(a, b string) error {
	if (m.target(a) == m.tmp) != (m.target(b) == m.tmp) {
		return syscall.EXDEV
	}
	return m.target(a).Link(a, b)
}
func (m *tempMount) Symlink(a, b string) error         { return m.target(b).Symlink(a, b) }
func (m *tempMount) Readlink(n string) (string, error) { return m.target(n).Readlink(n) }
