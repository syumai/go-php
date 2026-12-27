package internal

import (
	"context"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/syumai/go-php/internal/internal/wasm2go/base"
)

// Image keeps the copied tree private. Do not promote OpenRoot or return a
// writable file handle: MemFS itself permits writes even on O_RDONLY handles.
type Image struct {
	tree    base.FS
	entries map[string]*base.ImageEntry
}

func PrepareFS(ctx context.Context, src fs.FS) (*Image, error) {
	if src == nil {
		return nil, fs.ErrInvalid
	}
	tree, err := (RequestOptions{FS: src}).mount(ctx)
	if err != nil {
		return nil, err
	}
	return &Image{tree: tree, entries: tree.(*base.MemFS).ImageIndex()}, nil
}

type frozenFS struct{ image *Image }
type frozenFile struct {
	base.File
	info fs.FileInfo
}

func (f frozenFile) Stat() (fs.FileInfo, error) {
	if f.info != nil {
		return f.info, nil
	}
	return f.File.Stat()
}

func (f frozenFS) OpenFile(name string, flag int, perm os.FileMode) (base.File, error) {
	if flag&(os.O_WRONLY|os.O_RDWR|os.O_CREATE|os.O_TRUNC|os.O_APPEND) != 0 {
		return nil, fs.ErrPermission
	}
	if e := f.image.entries[strings.TrimPrefix(name, "/")]; e != nil {
		return frozenFile{File: e.Open(), info: e}, nil
	}
	file, err := f.image.tree.OpenFile(name, flag, perm)
	if err != nil {
		return nil, err
	}
	return frozenFile{File: file}, nil
}
func (f frozenFS) Stat(name string) (fs.FileInfo, error) {
	if e := f.image.entries[strings.TrimPrefix(name, "/")]; e != nil {
		return e, nil
	}
	return f.image.tree.Stat(name)
}
func (f frozenFS) Lstat(name string) (fs.FileInfo, error)    { return f.Stat(name) }
func (f frozenFS) Readlink(name string) (string, error)      { return f.image.tree.Readlink(name) }
func (frozenFS) Close() error                                { return nil }
func (frozenFS) Mkdir(string, os.FileMode) error             { return fs.ErrPermission }
func (frozenFS) Chmod(string, os.FileMode) error             { return fs.ErrPermission }
func (frozenFS) Chown(string, int, int) error                { return fs.ErrPermission }
func (frozenFS) Lchown(string, int, int) error               { return fs.ErrPermission }
func (frozenFS) Chtimes(string, time.Time, time.Time) error  { return fs.ErrPermission }
func (frozenFS) Lchtimes(string, time.Time, time.Time) error { return fs.ErrPermission }
func (frozenFS) Unlink(string) error                         { return fs.ErrPermission }
func (frozenFS) Rmdir(string) error                          { return fs.ErrPermission }
func (frozenFS) Rename(string, string) error                 { return fs.ErrPermission }
func (frozenFS) Symlink(string, string) error                { return fs.ErrPermission }
func (frozenFS) Link(string, string) error                   { return fs.ErrPermission }
func (frozenFile) Write([]byte) (int, error)                 { return 0, fs.ErrPermission }
func (frozenFile) WriteAt([]byte, int64) (int, error)        { return 0, fs.ErrPermission }
func (frozenFile) Truncate(int64) error                      { return fs.ErrPermission }
func (frozenFile) Chmod(os.FileMode) error                   { return fs.ErrPermission }
func (frozenFile) Chown(int, int) error                      { return fs.ErrPermission }
