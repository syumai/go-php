package gphp

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// The input list comes from the normal pack walk, after exclusions. Keep
// directory entries in app.zip and reuse the compressed file payloads.
type vendorEntry struct {
	name   string
	digest [sha256.Size]byte
}

func packVendor(ctx context.Context, root *os.Root, z *zip.Writer, entries []vendorEntry) error {
	if len(entries) == 0 {
		return nil
	}
	h := sha256.New()
	for _, e := range entries {
		fmt.Fprintf(h, "%q %x\n", e.name, e.digest)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return writeVendor(ctx, root, z, entries)
	}
	dir := filepath.Join(cache, "gphp", "vendor")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return writeVendor(ctx, root, z, entries)
	}
	key := filepath.Join(dir, fmt.Sprintf("%x.zip", h.Sum(nil)))
	r, err := zip.OpenReader(key)
	if err != nil {
		f, err := os.CreateTemp(dir, ".vendor-")
		if err != nil {
			return writeVendor(ctx, root, z, entries)
		}
		defer os.Remove(f.Name())
		w := zip.NewWriter(f)
		err = writeVendor(ctx, root, w, entries)
		if e := w.Close(); err == nil {
			err = e
		}
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return err
		}
		if err = os.Rename(f.Name(), key); err != nil {
			return err
		}
		r, err = zip.OpenReader(key)
		if err != nil {
			return err
		}
	}
	defer r.Close()
	if len(r.File) != len(entries) {
		return fmt.Errorf("invalid cached vendor archive, run gphp clean -modcache")
	}
	for i, file := range r.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		if file.Name != entries[i].name {
			return fmt.Errorf("invalid cached vendor entry %q", file.Name)
		}
		if err := z.Copy(file); err != nil {
			return err
		}
	}
	return nil
}

func writeVendor(ctx context.Context, root *os.Root, z *zip.Writer, entries []vendorEntry) error {
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		file, err := root.Open(entry.name)
		if err != nil {
			return err
		}
		err = writeVendorFile(z, file, entry)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func writeVendorFile(z *zip.Writer, file *os.File, entry vendorEntry) error {
	dst, err := z.Create(entry.name)
	if err != nil {
		return err
	}
	h := sha256.New()
	if _, err = io.Copy(io.MultiWriter(dst, h), file); err != nil {
		return err
	}
	if [32]byte(h.Sum(nil)) != entry.digest {
		return fmt.Errorf("%s changed during packaging", entry.name)
	}
	return nil
}
