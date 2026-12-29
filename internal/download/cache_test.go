package download

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetch(t *testing.T) {
	dir := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "source") }))
	defer server.Close()
	get := func(limit int64) error {
		_, err := Fetch(t.Context(), dir, "pkg", server.URL, limit, func(data []byte) error {
			if !bytes.Equal(data, []byte("source")) {
				return fmt.Errorf("bad archive")
			}
			return nil
		})
		return err
	}
	if get(5) == nil {
		t.Fatal("oversized download")
	}
	file := filepath.Join(dir, "pkg")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("published failed download")
	}
	if err := os.WriteFile(file, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := get(6); err != nil {
		t.Fatal(err)
	}
	server.Close()
	if err := get(6); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if get(6) == nil {
		t.Fatal("used corrupt archive offline")
	}
}
