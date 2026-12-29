package internal

import (
	"context"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/syumai/phpwasm2go/base"
)

// Packed holds immutable application bytes. Only an embedded ZIP is eligible.
// Each mount builds fresh directory entries and detaches files on writable open.
type Packed struct {
	fs.FS
	files map[string][]byte
}

func PreparePacked(ctx context.Context, src fs.FS) (*Packed, error) {
	p := &Packed{FS: src, files: map[string][]byte{}}
	err := fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			p.files[name] = nil
			return nil
		}
		if !d.Type().IsRegular() {
			return fs.ErrInvalid
		}
		b, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		if b == nil {
			b = []byte{}
		}
		p.files[name] = b
		return nil
	})
	return p, err
}

type overlay struct {
	base.FS
	mu       sync.Mutex
	borrowed map[string][]byte
}

func (p *Packed) mount(ctx context.Context) (base.FS, error) {
	mem := base.NewMemFS()
	o := &overlay{FS: mem, borrowed: make(map[string][]byte, len(p.files))}
	for name, b := range p.files {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if name == "." {
			continue
		}
		if b == nil {
			if err := mem.MkdirAll(name, 0755); err != nil {
				return nil, err
			}
			continue
		}
		if dir := path.Dir(name); dir != "." {
			if err := mem.MkdirAll(dir, 0755); err != nil {
				return nil, err
			}
		}
		if err := mem.ImportFile(name, b, 0644); err != nil {
			return nil, err
		}
		o.borrowed[name] = b
	}
	return o, nil
}

func canonical(name string) string { return strings.TrimPrefix(path.Clean("/"+name), "/") }

func (o *overlay) OpenFile(name string, flags int, perm os.FileMode) (base.File, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	key := canonical(name)
	write := flags&(os.O_WRONLY|os.O_RDWR|os.O_TRUNC) != 0
	if b, ok := o.borrowed[key]; ok && write {
		// Replace bytes on the same node so existing readers observe changes.
		if err := o.FS.(*base.MemFS).WriteFile(key, b, 0644); err != nil {
			return nil, err
		}
		delete(o.borrowed, key)
	}
	f, err := o.FS.OpenFile(name, flags, perm)
	if err != nil || flags&(os.O_WRONLY|os.O_RDWR) != 0 {
		return f, err
	}
	// MemFS permits writes through read-only handles.
	return frozenFile{File: f}, nil
}
func (o *overlay) Unlink(name string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if err := o.FS.Unlink(name); err != nil {
		return err
	}
	delete(o.borrowed, canonical(name))
	return nil
}
func (o *overlay) Rename(from, to string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if err := o.FS.Rename(from, to); err != nil {
		return err
	}
	a, b := canonical(from), canonical(to)
	if a == b {
		return nil
	}
	delete(o.borrowed, b)
	for name, data := range o.borrowed {
		if name == a || strings.HasPrefix(name, a+"/") {
			delete(o.borrowed, name)
			o.borrowed[b+name[len(a):]] = data
		}
	}
	return nil
}
