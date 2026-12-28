// Package gphp implements the project commands behind cmd/gphp.
package gphp

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/syumai/go-php/internal/app"
	"github.com/syumai/go-php/internal/mod"
)

const usage = `gphp runs PHP applications on the embedded Go interpreter.

  gphp ext sdk DIR | ext build [-I include] [-o DIR] file.c [library.a ...]
  gphp run [-pecl] [-ext DIR] [-timeout duration] [-root dir] script.php [args...]
  gphp run [-pecl] [-f file | -r code | -] [args...]
  gphp run [-pecl] -l file.php | -m | -v
  gphp build [-pecl] [-ext DIR] [-purego] [-root dir] [-o output] script.php
  gphp test [-pecl] [-ext DIR] [-root dir] [-v] [-j N] [-c [-purego] -o output] [paths...]
  gphp http run [-pecl] [-ext DIR] [-readonly] [-root dir] [-addr localhost:8080] public/index.php
  gphp http build [-pecl] [-ext DIR] [-purego] [-readonly] [-root dir] [-o output] public/index.php
  gphp image build [-pecl] [-ext DIR] [-purego] [-http] [-push] -t tag script.php
  gphp get package[@version]...
  gphp mod tidy | download [--locked] [--no-dev] [--composer]
  gphp clean -modcache
  gphp licenses [-strict] [-binary executable]
  gphp version

Use -no-sync to skip first-run installation of locked dependencies.`

func Run(ctx context.Context, args []string) (int, error) {
	if len(args) == 0 {
		fmt.Println(usage)
		return 2, nil
	}

	command, args := args[0], args[1:]
	var spec app.Spec
	switch command {
	case "help", "-h", "--help":
		fmt.Println(usage)
		return 0, nil
	case "ext":
		return 0, extensionCmd(ctx, args)
	case "licenses":
		return 0, licenses(args, os.Stdout)
	case "version", "-v":
		return spec.Eval(ctx, ".", "<?= 'PHP ', PHP_VERSION, PHP_EOL ?>", nil)
	case "get", "mod", "clean":
		return mod.Run(ctx, command, args)
	case "image":
		if len(args) == 0 || args[0] != "build" {
			return 2, fmt.Errorf("expected image build")
		}
		args = args[1:]
	case "http":
		if len(args) == 0 || (args[0] != "run" && args[0] != "build") {
			return 2, fmt.Errorf("expected http run or http build")
		}
		spec.HTTP = true
		command, args = args[0], args[1:]
	case "run", "build", "test":
	default:
		return 2, fmt.Errorf("unknown command %q\n%s", command, usage)
	}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	if command == "build" || command == "image" || command == "test" {
		f.BoolVar(&spec.PureGo, "purego", false, "omit optional PHP extensions and use the Go compatibility subset")
	}
	f.BoolVar(&spec.PECL, "pecl", false, "use PHP with igbinary, msgpack, ds, redis, brotli and timezonedb")
	f.Func("ext", "trusted extension package or C source (repeatable)", func(v string) error {
		if v == "" {
			return fmt.Errorf("missing extension path")
		}
		spec.ExtensionPaths = append(spec.ExtensionPaths, v)
		return nil
	})
	root := f.String("root", "", "application root")
	var out, tag string
	var php phpFlags
	noSync := f.Bool("no-sync", false, "skip installing missing locked dependencies")
	var push bool
	if command == "image" {
		f.StringVar(&tag, "t", "", "Docker image tag")
		f.BoolVar(&push, "push", false, "push the built image")
		f.BoolVar(&spec.HTTP, "http", false, "package an HTTP server")
	}
	if !spec.HTTP && command != "image" {
		f.BoolVar(&spec.Collation, "collation", false, "deprecated, ICU collation is always available")
	}
	var timeout time.Duration
	var compile bool
	if command == "build" || command == "test" {
		f.StringVar(&out, "o", "", "output executable")
	}
	if command == "test" {
		f.BoolVar(&compile, "c", false, "compile tests")
		spec.Test = true
		spec.TestFlags(f)
	} else if spec.HTTP {
		spec.HTTPFlags(f)
	} else if command == "run" {
		f.DurationVar(&timeout, "timeout", 0, "PHP execution timeout (zero disables)")
		php.register(f)
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 2, err
	}
	args = f.Args()
	if spec.PECL && spec.PureGo {
		return 2, fmt.Errorf("-pecl cannot be combined with -purego")
	}
	if len(spec.ExtensionPaths) > 0 && spec.PureGo {
		return 2, fmt.Errorf("-ext cannot be combined with -purego")
	}
	if len(spec.ExtensionPaths) > 0 && command == "run" && (php.inline || php.modules || php.version || php.lint || len(args) == 0 && php.file == "" || len(args) > 0 && args[0] == "-") {
		return 2, fmt.Errorf("-ext requires a script file")
	}
	if spec.Test && spec.PureGo && !compile {
		return 2, fmt.Errorf("-purego requires test -c")
	}
	if timeout < 0 {
		return 2, fmt.Errorf("-timeout cannot be negative")
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	if command == "run" && !spec.HTTP {
		if err := php.check(); err != nil {
			return 2, err
		}
		if php.file != "" {
			args = append([]string{php.file}, args...)
		}
		if *root == "" && (php.inline || php.modules || php.version || len(args) == 0 || args[0] == "-") {
			*root = "."
		}
		switch {
		case php.modules:
			return evalPHP(ctx, spec, *root, `<?php $m=get_loaded_extensions(); sort($m,SORT_STRING|SORT_FLAG_CASE); echo implode(PHP_EOL,$m),PHP_EOL;`, nil)
		case php.version:
			return evalPHP(ctx, spec, *root, "<?= 'PHP ', PHP_VERSION, PHP_EOL ?>", nil)
		case php.lint:
			if len(args) != 1 {
				return 2, fmt.Errorf("expected -l file.php")
			}
			if args[0] == "-" {
				return lintPHP(ctx, spec, *root, "php://stdin")
			}
		case php.inline:
			return evalPHP(ctx, spec, *root, "<?php "+php.code, args)
		case len(args) == 0 || args[0] == "-":
			return stdinPHP(ctx, spec, *root, args)
		}
	}
	if spec.Test {
		if *root == "" {
			*root = "."
		}
		if len(args) == 0 {
			args = []string{"tests"}
		}
		var err error
		*root, err = filepath.Abs(*root)
		if err != nil {
			return 1, err
		}
		spec.Tests, err = app.Discover(os.DirFS(*root), args)
		if err != nil {
			return 1, err
		}
		args = nil
	} else {
		if len(args) == 0 {
			return 2, fmt.Errorf("missing PHP script")
		}
		entry, err := filepath.Abs(args[0])
		if err != nil {
			return 1, err
		}
		if *root == "" {
			*root = projectDir(entry)
		}
		*root, err = filepath.Abs(*root)
		if err != nil {
			return 1, err
		}
		name, err := filepath.Rel(*root, entry)
		if err != nil || !filepath.IsLocal(name) {
			return 1, fmt.Errorf("script outside application root")
		}
		if info, err := os.Stat(entry); err != nil || !info.Mode().IsRegular() {
			return 1, fmt.Errorf("invalid script %s", entry)
		}
		spec.Entry = filepath.ToSlash(name)
		args = args[1:]
	}
	if php.lint {
		return lintPHP(ctx, spec, *root, spec.Entry)
	}
	if command == "image" && (tag == "" || len(args) != 0) {
		return 2, fmt.Errorf("expected -t tag and a single entry point")
	}
	if (command == "build" || compile) && len(args) > 0 {
		return 2, fmt.Errorf("pass arguments to the built program")
	}
	if spec.Test && out != "" && !compile {
		return 2, fmt.Errorf("-o requires -c")
	}
	if !*noSync {
		if status, err := mod.Sync(ctx, *root); err != nil || status != 0 {
			return status, err
		}
	}
	if command == "image" {
		if spec.HTTP {
			spec.Addr = ":8080"
		}
		return 0, imageBuild(*root, tag, push, spec)
	}
	if command == "build" || compile {
		if out == "" {
			if spec.Test {
				out = filepath.Base(*root) + ".test"
			} else {
				out = strings.TrimSuffix(filepath.Base(spec.Entry), ".php")
				if !strings.HasSuffix(spec.Entry, ".php") {
					out += ".bin"
				}
			}
		}
		return 0, build(*root, out, spec)
	}
	if spec.PECL || len(spec.ExtensionPaths) > 0 {
		return runExtensions(ctx, *root, spec, args)
	}
	return spec.Execute(ctx, *root, nil, args)
}

func projectDir(entry string) string {
	start := filepath.Dir(entry)
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "composer.json")); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil || dir == filepath.Dir(dir) {
			break
		}
	}
	if filepath.Base(start) == "public" {
		return filepath.Dir(start)
	}
	return start
}
