package internal

import (
	"io"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
)

func TestImageIndex(t *testing.T) {
	data := []byte("hello")
	img, err := PrepareFS(t.Context(), fstest.MapFS{"dir/file": {Data: data}, "empty": {}})
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 'X'
	mount := frozenFS{img}
	for _, name := range []string{"dir/file", "/dir/file", "dir/../dir/file", "./dir/file"} {
		a, err := mount.OpenFile(name, os.O_RDONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		b, err := mount.OpenFile(name, os.O_RDONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.Seek(3, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		if _, err := a.WriteAt([]byte("x"), 0); err != fs.ErrPermission {
			t.Fatal("writable image")
		}
		for _, pair := range []struct {
			f    io.ReadCloser
			want string
		}{{a, "lo"}, {b, "hello"}} {
			got, err := io.ReadAll(pair.f)
			if err != nil || string(got) != pair.want {
				t.Fatalf("%q: %q %v", name, got, err)
			}
			pair.f.Close()
		}
		info, err := mount.Stat(name)
		if err != nil || info.Size() != 5 || info.Sys() == nil {
			t.Fatalf("bad file metadata: %v", err)
		}
	}
	if _, err := mount.Stat("dir/file/"); err == nil {
		t.Fatal("trailing slash on a regular file")
	}
	if fi, err := mount.Lstat("empty"); err != nil || fi.Size() != 0 {
		t.Fatal("empty file")
	}
}
