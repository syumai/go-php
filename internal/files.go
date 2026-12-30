package internal

import (
	"context"
	"fmt"
	"io"
	"io/fs"

	"github.com/syumai/phpwasm2go/base"
)

type RequestOptions struct {
	Uploads        [][]byte
	MaxMemory      uint64
	Native         func([]byte, uint32) int32
	Image          *Image
	Root           string
	FS             fs.FS
	Env            []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

func (o RequestOptions) mount(ctx context.Context) (base.FS, error) {
	if f, ok := o.FS.(*FixtureFS); ok {
		return f.mount(ctx)
	}
	if o.Image != nil {
		if o.Image.tree == nil {
			return nil, fs.ErrInvalid
		}
		return frozenFS{o.Image}, nil
	}
	if o.Root != "" {
		return base.HostFS(o.Root)
	}
	if p, ok := o.FS.(*Packed); ok {
		return p.mount(ctx)
	}
	mem := base.NewMemFS()
	if o.FS == nil {
		return mem, nil
	}
	err := fs.WalkDir(o.FS, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if name == "." {
			return nil
		}
		if d.IsDir() {
			return mem.MkdirAll(name, 0755)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported application file %q", name)
		}
		b, err := fs.ReadFile(o.FS, name)
		if err != nil {
			return err
		}
		// fs.ReadFile returns bytes owned by its caller. WalkDir visits parents first.
		return mem.ImportFile(name, b, 0644)
	})
	return mem, err
}
