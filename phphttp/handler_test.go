package phphttp

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	php "github.com/syumai/go-php"
)

func TestHTTP(t *testing.T) {
	files := fstest.MapFS{
		"public/index.php": {Data: []byte(`<?php require __DIR__.'/../vendor/load.php'; header("X-Name: PHP");http_response_code(201);echo $_GET['q'],$_POST['a'],$_COOKIE['b']; exit;`)},
		"vendor/load.php":  {Data: []byte(`<?php echo "loaded";`)},
	}

	cfg := php.Config{FS: files}
	r := httptest.NewRequest("POST", "/route?q=query", strings.NewReader("a=form"))
	r.Header.Set("Cookie", "b=cookie")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	Handler(cfg, "public/index.php").ServeHTTP(w, r)
	if w.Code != 201 || w.Header().Get("X-Name") != "PHP" || w.Body.String() != "loadedqueryformcookie" {
		t.Fatal(w.Code, w.Header(), w.Body.String())
	}
}

func TestServerVariables(t *testing.T) {

	files := fstest.MapFS{"public/index.php": {Data: []byte(`<?php
 echo implode("|",[$_SERVER["SERVER_NAME"],$_SERVER["SERVER_PORT"],$_SERVER["HTTPS"],
 $_SERVER["REQUEST_SCHEME"],$_SERVER["DOCUMENT_ROOT"],$_SERVER["SCRIPT_NAME"],
 $_SERVER["CONTENT_LENGTH"],$_SERVER["REMOTE_ADDR"]]);`)}}
	cfg := php.Config{FS: files}
	req := httptest.NewRequest("POST", "https://example.org:8443/path", strings.NewReader("a=1"))
	req.RemoteAddr = "127.0.0.1:1234"
	w := httptest.NewRecorder()
	Handler(cfg, "public/index.php").ServeHTTP(w, req)
	if got := w.Body.String(); got != "example.org|8443|on|https|/public|/index.php|3|127.0.0.1" {
		t.Fatal(got)
	}
}

func TestRequestBody(t *testing.T) {

	files := fstest.MapFS{"index.php": {Data: []byte(`<?php
 $a=file_get_contents("php://input");
 $b=file_get_contents("php://input");
 echo $a===$b ? $a : "mismatch";`)}}
	cfg := php.Config{FS: files}
	handler := Handler(cfg, "index.php")
	for _, body := range []string{"", "a\x00b\xff", `{"hello":"東京"}`, strings.Repeat("x", 2<<20)} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("PUT", "/", strings.NewReader(body)))
		if w.Code != 200 || w.Body.String() != body {
			t.Fatalf("status %d, received %d of %d bytes", w.Code, w.Body.Len(), len(body))
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", (2<<20)+1))))
	if w.Code != 413 {
		t.Fatalf("expected 413, got %d", w.Code)
	}
}

func TestIndependentRequests(t *testing.T) {
	files := fstest.MapFS{"index.php": {Data: []byte(`<?php
 echo $previous ?? 'fresh';
 $previous='leaked';
 register_shutdown_function(static function(){ echo '-closed'; });`)}}
	h := Handler(php.Config{FS: files}, "index.php")
	for range 3 {
		t.Run("request", func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			if w.Code != 200 || w.Body.String() != "fresh-closed" {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
}
