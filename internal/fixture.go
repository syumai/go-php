package internal

import (
	"context"
	"io/fs"
	"os"
	"path"
	"time"

	"github.com/syumai/phpwasm2go/base"
)

// FixtureFS selects a private PHPT source over the original request mount.
type FixtureFS struct {
	fs.FS
	Root   string
	Image  *Image
	Name   string
	Source []byte
}

type fixtureMount struct {
	base.FS
	name string
	mem  *base.MemFS
}

func (f *FixtureFS) mount(ctx context.Context) (base.FS, error) {
	m := base.NewMemFS()
	if err := m.MkdirAll(path.Dir(f.Name), 0755); err != nil {
		return nil, err
	}
	if err := m.ImportFile(f.Name, append([]byte(nil), f.Source...), 0644); err != nil {
		return nil, err
	}
	root, err := (RequestOptions{Root: f.Root, Image: f.Image, FS: f.FS}).mount(ctx)
	if err != nil {
		return nil, err
	}
	return &fixtureMount{root, f.Name, m}, nil
}

func (m *fixtureMount) at(name string) base.FS {
	if path.Clean(name) == m.name {
		return m.mem
	}
	return m.FS
}
func (m *fixtureMount) OpenFile(name string, flag int, perm os.FileMode) (base.File, error) {
	return m.at(name).OpenFile(name, flag, perm)
}
func (m *fixtureMount) Stat(name string) (os.FileInfo, error)  { return m.at(name).Stat(name) }
func (m *fixtureMount) Lstat(name string) (os.FileInfo, error) { return m.at(name).Lstat(name) }
func (m *fixtureMount) Readlink(name string) (string, error)   { return m.at(name).Readlink(name) }
func (m *fixtureMount) Unlink(name string) error               { return m.at(name).Unlink(name) }
func (m *fixtureMount) Chmod(name string, mode os.FileMode) error {
	return m.at(name).Chmod(name, mode)
}
func (m *fixtureMount) Chown(name string, uid int, gid int) error {
	return m.at(name).Chown(name, uid, gid)
}
func (m *fixtureMount) Lchown(name string, uid int, gid int) error {
	return m.at(name).Lchown(name, uid, gid)
}
func (m *fixtureMount) Chtimes(name string, a time.Time, b time.Time) error {
	return m.at(name).Chtimes(name, a, b)
}
func (m *fixtureMount) Lchtimes(name string, a time.Time, b time.Time) error {
	return m.at(name).Lchtimes(name, a, b)
}
func (m *fixtureMount) Link(a, b string) error {
	if path.Clean(a) == m.name || path.Clean(b) == m.name {
		return fs.ErrPermission
	}
	return m.FS.Link(a, b)
}
func (m *fixtureMount) Rename(a, b string) error {
	if path.Clean(a) == m.name || path.Clean(b) == m.name {
		return fs.ErrPermission
	}
	return m.FS.Rename(a, b)
}
func (m *fixtureMount) Symlink(a, b string) error {
	if path.Clean(a) == m.name || path.Clean(b) == m.name {
		return fs.ErrPermission
	}
	return m.FS.Symlink(a, b)
}
