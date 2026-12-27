package php

import (
	"context"
	"encoding/base64"
	"errors"
	"io/fs"
	"path"
	"strings"

	"github.com/syumai/go-php/internal"
)

// RunFile runs a script in this interpreter, passing args after argv[0].
// Output is written to Config.Stdout and Config.Stderr. A PHP failure is
// returned as *PHPError. Use ExitCode to recognize exit().
func (r *PHP) RunFile(ctx context.Context, name string, args []string) error {
	name = path.Clean(strings.TrimPrefix(name, "/"))
	if !fs.ValidPath(name) || name == "." || strings.ContainsRune(name, 0) || !r.mounted {
		return errors.New("expected a file in a mounted application")
	}
	var s strings.Builder
	s.WriteString("$argv=[")
	for _, v := range append([]string{"/" + name}, args...) {
		s.WriteString("base64_decode('" + base64.StdEncoding.EncodeToString([]byte(v)) + "'),")
	}
	s.WriteString(`]; $argc=count($argv);
 $_SERVER['argv']=$argv; $_SERVER['argc']=$argc;
 $_SERVER['SCRIPT_FILENAME']=$_SERVER['SCRIPT_NAME']=$_SERVER['PHP_SELF']=$argv[0];
 $_SERVER['DOCUMENT_ROOT']='/';
 if(PHP_SAPI==='cli' && !defined('STDIN')){
 define('STDIN',fopen('php://stdin','rb'));
 define('STDOUT',fopen('php://output','wb'));
 define('STDERR',fopen('php://stderr','wb'));
 }
 require $argv[0];`)
	r.mu.Lock()
	defer r.mu.Unlock()
	result, err := r.eval(ctx, s.String())
	if writeErr := r.write(result); writeErr != nil {
		return writeErr
	}
	if err == nil && result.Error != nil {
		return result.Error
	}
	return err
}

// Image is a shared read-only application snapshot created by PrepareFS.
type Image = internal.Image

// PrepareFS copies regular files and directories once. Multiple interpreters
// and concurrent requests can share the resulting image via Config.Image.
func PrepareFS(ctx context.Context, src fs.FS) (*Image, error) { return internal.PrepareFS(ctx, src) }
