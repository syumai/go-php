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

// ExitCode returns the process exit code for a CLI request.
func (r Result) ExitCode() int {
	if r.Status == 0 {
		return 0
	}
	if r.Status >= 256 && r.Status <= 511 {
		return int(r.Status) - 256
	}
	return 1
}

// RunFile runs a script relative to the application root with positional
// arguments. PHP resolves includes, __FILE__ and __DIR__ in the mounted tree.
func (r *Runtime) RunFile(ctx context.Context, name string, args ...string) (Result, error) {
	name = path.Clean(strings.TrimPrefix(name, "/"))
	if !fs.ValidPath(name) || name == "." || strings.ContainsRune(name, 0) || (r.opts.Root == "" && r.opts.FS == nil && r.opts.Image == nil) {
		return Result{}, errors.New("expected a file in a mounted application")
	}
	var s strings.Builder
	s.WriteString("<?php $argv=[")
	for _, v := range append([]string{"/" + name}, args...) {
		s.WriteString("base64_decode('" + base64.StdEncoding.EncodeToString([]byte(v)) + "'),")
	}
	s.WriteString(`]; $argc=count($argv);
 $_SERVER['argv']=$argv; $_SERVER['argc']=$argc;
 $_SERVER['SCRIPT_FILENAME']=$_SERVER['SCRIPT_NAME']=$_SERVER['PHP_SELF']=$argv[0];
 $_SERVER['DOCUMENT_ROOT']='/';
 if(PHP_SAPI==='cli'){
 define('STDIN',fopen('php://stdin','rb'));
 define('STDOUT',fopen('php://output','wb'));
 define('STDERR',fopen('php://stderr','wb'));
 }
 require $argv[0];`)
	return r.Run(ctx, s.String())
}

// Image is a shared read-only application snapshot created by PrepareFS.
type Image = internal.Image

// PrepareFS copies regular files and directories once. Multiple runtimes
// and concurrent requests can share the resulting image via Config.Image.
func PrepareFS(ctx context.Context, src fs.FS) (*Image, error) { return internal.PrepareFS(ctx, src) }
