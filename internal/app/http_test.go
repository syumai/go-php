package app

import (
	php "github.com/syumai/go-php"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHTTP(t *testing.T) {
	files := fstest.MapFS{
		"public/index.php": {Data: []byte(`<?php require __DIR__.'/../vendor/load.php'; header("X-Name: PHP");http_response_code(201);echo $_GET['q'],$_POST['a'],$_COOKIE['b']; exit;`)},
		"vendor/load.php":  {Data: []byte(`<?php echo "loaded";`)},
	}
	ctx := t.Context()
	rt, err := php.NewWithConfig(ctx, php.Config{FS: files})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	r := httptest.NewRequest("POST", "/route?q=query", strings.NewReader("a=form"))
	r.Header.Set("Cookie", "b=cookie")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handler(rt, "public/index.php").ServeHTTP(w, r)
	if w.Code != 201 || w.Header().Get("X-Name") != "PHP" || w.Body.String() != "loadedqueryformcookie" {
		t.Fatal(w.Code, w.Header(), w.Body.String())
	}
}
