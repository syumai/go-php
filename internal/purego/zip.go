package purego

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"strings"
)

// Only regular files with unambiguous relative names cross the bridge.
func validEntry(name string) bool {
	return name != "." && len(name) <= 1024 && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00")
}

type entry struct {
	Name string
	Data []byte
}

func pack(b []byte) (any, error) {
	var files []entry
	if json.Unmarshal(b, &files) != nil || len(files) > 256 {
		return false, nil
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, f := range files {
		if !validEntry(f.Name) {
			return false, nil
		}
		dst, err := w.Create(f.Name)
		if err != nil {
			return false, nil
		}
		if _, err = dst.Write(f.Data); err != nil {
			return false, nil
		}
	}
	if w.Close() != nil || buf.Len() > limit {
		return false, nil
	}
	return codec.EncodeToString(buf.Bytes()), nil
}

func unpack(b []byte) (any, error) {
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(r.File) > 256 {
		return false, nil
	}
	files := make([]entry, 0, len(r.File))
	remaining := limit
	seen := make(map[string]bool)
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !validEntry(f.Name) || !f.Mode().IsRegular() || seen[f.Name] || f.UncompressedSize64 > uint64(remaining) {
			return false, nil
		}
		seen[f.Name] = true
		src, err := f.Open()
		if err != nil {
			return false, nil
		}
		data, err := io.ReadAll(io.LimitReader(src, int64(remaining)+1))
		src.Close()
		if err != nil || len(data) > remaining {
			return false, nil
		}
		remaining -= len(data)
		files = append(files, entry{f.Name, data})
	}
	return files, nil
}
