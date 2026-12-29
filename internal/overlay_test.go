package internal

import (
	"io"
	"os"
	"testing"
	"testing/fstest"
)

func TestOverlay(t *testing.T) {
	p, err := PreparePacked(t.Context(), fstest.MapFS{"a/x": {Data: []byte("abc")}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := p.mount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.mount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	reader, err := a.OpenFile("a/x", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reader.Write([]byte("bad")); err == nil {
		t.Fatal("writable reader")
	}
	if err := a.Rename("a", "b"); err != nil {
		t.Fatal(err)
	}
	writer, err := a.OpenFile("/b/./x", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteAt([]byte("!"), 1); err != nil {
		t.Fatal(err)
	}
	if err := a.Unlink("b/x"); err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(reader); err != nil || string(got) != "a!c" {
		t.Fatal(string(got), err)
	}
	other, err := b.OpenFile("a/x", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(other); err != nil || string(got) != "abc" {
		t.Fatal(string(got), err)
	}
}
