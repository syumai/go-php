package phphttp

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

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

func TestNestedScript(t *testing.T) {
	cfg := php.Config{FS: fstest.MapFS{"www/admin/edit.php": {Data: []byte(`<?php
 echo implode("|",[$_SERVER["DOCUMENT_ROOT"],$_SERVER["SCRIPT_NAME"],$_SERVER["PHP_SELF"],
 $_COOKIE["test"],$_POST["edit"]["name"],from_host()]);`)}}}
	opts := Options{DocumentRoot: "www", Setup: func(p *php.PHP) error {
		return p.Bind("from_host", func(context.Context, []php.Value) (php.Value, error) { return php.ValueOf(42), nil })
	}}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("edit[name]", "Tokyo"); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/admin/edit.php", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Cookie", "test=a%7Cb+c")
	w := httptest.NewRecorder()
	opts.Handler(cfg, "www/admin/edit.php").ServeHTTP(w, req)
	if w.Code != 200 || w.Body.String() != "/www|/admin/edit.php|/admin/edit.php|a|b+c|Tokyo|42" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestDocumentRoot(t *testing.T) {
	w := httptest.NewRecorder()
	opts := Options{DocumentRoot: "public"}
	opts.Handler(php.Config{}, "private/index.php").ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || !strings.Contains(w.Body.String(), "outside document root") {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestRequestTimeout(t *testing.T) {
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte("<?php echo 'complete';")}}}
	w := httptest.NewRecorder()
	Options{Timeout: time.Nanosecond}.Handler(cfg, "index.php").ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code < 500 || strings.Contains(w.Body.String(), "complete") {
		t.Fatalf("expired request returned %d %q", w.Code, w.Body.String())
	}
}

func TestWorkerLimit(t *testing.T) {
	entered := make(chan struct{}, 2)
	resume := make(chan struct{})
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte("<?php echo 'ok';")}}}
	h := (Options{Workers: 1, Setup: func(*php.PHP) error { entered <- struct{}{}; <-resume; return nil }}).Handler(cfg, "index.php")
	done := make(chan string, 2)
	request := func(ctx context.Context) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		done <- w.Body.String()
	}
	go request(t.Context())
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("first request did not start")
	}
	ctx, cancel := context.WithCancel(t.Context())
	go request(ctx)
	select {
	case <-entered:
		close(resume)
		t.Fatal("admitted two requests")
	case <-time.After(30 * time.Millisecond):
	}
	cancel()
	select {
	case body := <-done:
		if body != "" {
			t.Error(body)
		}
	case <-time.After(time.Second):
		close(resume)
		t.Fatal("queued request did not cancel")
	}
	close(resume)
	if body := <-done; body != "ok" {
		t.Fatal(body)
	}
	request(t.Context())
	if body := <-done; body != "ok" {
		t.Fatal(body)
	}
}

func TestQueueOverflow(t *testing.T) {
	h := (Options{Workers: 1}).Handler(php.Config{FS: fstest.MapFS{"index.php": {Data: []byte("ok")}}}, "index.php")
	done := make(chan int, 2)
	writers := make([]*io.PipeWriter, 2)
	for i := range writers {
		reader, w := io.Pipe()
		writers[i] = w
		go func() {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("POST", "/", reader))
			done <- rec.Code
		}()
		// A successful write proves admission before the next upload starts.
		if _, err := w.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 503 {
		t.Error(rec.Code)
	}
	for _, w := range writers {
		w.Close()
	}
	for range writers {
		if code := <-done; code != 200 {
			t.Fatal(code)
		}
	}
}

func TestUpload(t *testing.T) {
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	if _, err := m.CreateFormFile("empty", ""); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.bin", "b.bin"} {
		f, err := m.CreateFormFile("docs[]", name)
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte("x\x00y"))
	}
	m.Close()
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte(`<?php $x=$_FILES['docs'];echo $_FILES['empty']['error'],$x['name'][1],$x['error'][0],$x['size'][0],file_get_contents($x['tmp_name'][1]);`)}}}
	req := httptest.NewRequest("POST", "/", &body)
	req.Header.Set("Content-Type", m.FormDataContentType())
	w := httptest.NewRecorder()
	Handler(cfg, "index.php").ServeHTTP(w, req)
	if w.Code != 200 || w.Body.String() != "4b.bin03x\x00y" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestStreaming(t *testing.T) {
	for _, tail := range []string{"echo 'end';", "throw new Exception('late');"} {
		cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte(`<?php http_response_code(201);echo "a\0b";ob_flush();` + tail)}}}
		w := httptest.NewRecorder()
		(Options{Stream: true}).Handler(cfg, "index.php").ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		want := "a\x00b"
		if strings.HasPrefix(tail, "echo") {
			want += "end"
		}
		if w.Code != 201 || !w.Flushed || w.Body.String() != want {
			t.Fatal(w.Code, w.Flushed, w.Body.String())
		}
	}
}

func TestNestedUploads(t *testing.T) {
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	for _, field := range []string{"my.docs[team][3]", "my.docs[team][]", "my.docs[][avatar]"} {
		f, err := m.CreateFormFile(field, "one.txt")
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte("hello"))
	}
	m.Close()
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte(`<?php
 $f=$_FILES['my_docs'];
 echo $f['name']['team'][3],$f['size']['team'][4],$f['error'][0]['avatar'],file_get_contents($f['tmp_name']['team'][4]);`)}}}
	req := httptest.NewRequest("POST", "/", &body)
	req.Header.Set("Content-Type", m.FormDataContentType())
	w := httptest.NewRecorder()
	Handler(cfg, "index.php").ServeHTTP(w, req)
	if w.Code != 200 || w.Body.String() != "one.txt50hello" {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestInvalidUploadPaths(t *testing.T) {
	for _, field := range []string{"a[b", "a[]suffix", "a[b[c]", "a" + strings.Repeat("[]", 65)} {
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		if _, err := m.CreateFormFile(field, "x"); err != nil {
			t.Fatal(err)
		}
		m.Close()
		if _, _, err := multipartFields(body.Bytes(), m.Boundary()); err == nil {
			t.Fatal(field)
		}
	}
}

func TestUploadSAPI(t *testing.T) {
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	for _, data := range []string{"x\x00y", ""} {
		f, err := m.CreateFormFile("docs[]", "../index.php")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(f, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	cfg := php.Config{FS: fstest.MapFS{"index.php": {Data: []byte(`<?php
 [$a,$b]=$_FILES['docs']['tmp_name'];
 $_FILES['docs']['tmp_name'][0]=__FILE__;
 $__gphp_paths=[__FILE__];
 echo json_encode([is_uploaded_file($a), move_uploaded_file($a,'/tmp/saved'),
 move_uploaded_file($a,'/tmp/again'), is_uploaded_file($a),
 is_uploaded_file('/tmp/saved'), bin2hex(file_get_contents('/tmp/saved')),
 is_uploaded_file($b), filesize($b), is_uploaded_file(__FILE__),
 move_uploaded_file(__FILE__,'/tmp/stolen')]);`)}}}
	req := httptest.NewRequest("POST", "/", &body)
	req.Header.Set("Content-Type", m.FormDataContentType())
	w := httptest.NewRecorder()
	Handler(cfg, "index.php").ServeHTTP(w, req)
	if w.Code != 200 || w.Body.String() != `[true,true,false,false,false,"780079",true,0,false,false]` {
		t.Fatal(w.Code, w.Body.String())
	}
}
