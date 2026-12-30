package phphttp_test

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phphttp"
)

func TestUploadBoundary(t *testing.T) {
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte(`<?php
 $paths=$_FILES['files']['tmp_name'];
 foreach($paths as $i=>$file){
    if (!is_uploaded_file($file) || file_get_contents($file)!==str_repeat(chr($i),100000)) exit(1);
 }
 echo count(array_unique($paths));`)}}}
	handler := phphttp.Handler(cfg, "index.php")
	for _, tc := range []struct{ count, size, status int }{
		{20, 100000, 200},
		{21, 1, 400},
		{21, 100000, 413},
	} {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		for i := 0; i < tc.count; i++ {
			f, err := w.CreateFormFile("files[]", "a.bin")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.Write(bytes.Repeat([]byte{byte(i)}, tc.size)); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/", &body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.status || tc.status == 200 && rec.Body.String() != "20" {
			t.Fatalf("%+v got %d %q", tc, rec.Code, rec.Body.String())
		}
	}
}
