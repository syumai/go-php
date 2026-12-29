package mod

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// Cache a complete extraction by ZIP digest. Never hardlink writable project
// files to another project or publish a partially unpacked distribution.
func unpackCached(cache string, data []byte, dest string) error {
	parent := filepath.Join(cache, "trees")
	key := filepath.Join(parent, fmt.Sprintf("%x", sha256.Sum256(data)))
	if st, err := os.Stat(key); err == nil && st.IsDir() {
		return os.CopyFS(dest, os.DirFS(key))
	}
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".unpack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err = unpack(data, stage); err != nil {
		return err
	}
	if err = os.Rename(stage, key); err != nil {
		if st, e := os.Stat(key); e != nil || !st.IsDir() {
			return err
		}
	}
	return os.CopyFS(dest, os.DirFS(key))
}
