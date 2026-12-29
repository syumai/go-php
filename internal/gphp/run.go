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
	"github.com/syumai/go-php/internal/fpm"
	"github.com/syumai/go-php/internal/mod"
)

const usage = `gphp runs PHP applications on the embedded Go interpreter.

  gphp ext list | ext sdk DIR | ext build [-I include] [-o DIR] file.c|DIR [library.a ...]
  gphp ext build [-o DIR] pecl:name[@version] | pie:vendor/name[@version]
  gphp run [-ext SOURCE] [-timeout duration] [-root dir] script.php [args...]
  gphp run [-ext SOURCE] [-f file | -r code | -] [args...]
  gphp run [-ext SOURCE] -l file.php | -m | -v
  gphp build [-ext SOURCE] [-root dir] [-o output] script.php
  gphp test [-ext SOURCE] [-root dir] [-v] [-j N] [-c -o output] [paths...]
  gphp http run [-ext SOURCE] [-readonly] [-root dir] [-addr localhost:8080] public/index.php
  gphp http build [-ext SOURCE] [-readonly] [-root dir] [-o output] public/index.php
  gphp fpm [run|build] [-y pool.conf] [-addr address] public/index.php
  gphp fcgi run [-pm static|dynamic|ondemand] [-max-children N] [-max-requests N] [-ext SOURCE] [-readonly] [-root dir] [-addr 127.0.0.1:9000] public/index.php
  gphp fcgi build [-ext SOURCE] [-readonly] [-root dir] [-o output] public/index.php
  gphp image build [-ext pecl:name] [-http | -fcgi] [-push] -t tag script.php
  gphp get package[@version]...
  gphp mod tidy | download [--locked] [--no-dev] [--composer]
  gphp clean -modcache
  gphp licenses [-strict] [-binary executable]
  gphp version

SOURCE is a C file, a prebuilt directory or a package shown by gphp ext list.
GPHPNATIVE selects link (default) or load for trusted native C extensions.
Both execute with host privileges.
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
	case "http", "fcgi", "fastcgi", "fpm":
		spec.FastCGI = command != "http"
		if command == "fpm" && len(args) > 0 && args[0] != "run" && args[0] != "build" {
			spec.HTTP = true
			command = "run"
			break
		}
		if len(args) == 0 || (args[0] != "run" && args[0] != "build") {
			return 2, fmt.Errorf("expected %s run or %s build", command, command)
		}
		spec.HTTP = true
		command, args = args[0], args[1:]
	case "run", "build", "test":
	default:
		return 2, fmt.Errorf("unknown command %q\n%s", command, usage)
	}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.Func("ext", "trusted extension directory, package or C source (repeatable)", func(v string) error {
		if v == "" {
			return fmt.Errorf("missing extension path")
		}
		if packageSpec(v) {
			for _, item := range strings.Split(v, ",") {
				if !packageSpec(item) {
					return fmt.Errorf("expected pecl: or pie: package in %q", v)
				}
				spec.ExtensionPaths = append(spec.ExtensionPaths, item)
			}
		} else {
			spec.ExtensionPaths = append(spec.ExtensionPaths, v)
		}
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
		f.BoolVar(&spec.FastCGI, "fcgi", false, "package a FastCGI responder")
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
	if command == "image" && spec.FastCGI {
		if spec.HTTP {
			return 2, fmt.Errorf("choose either -http or -fcgi")
		}
		spec.HTTP = true
	}
	if spec.FastCGI && command != "image" {
		if err := spec.Pool.Validate(); err != nil {
			return 2, err
		}
	}
	args = f.Args()
	if err := selectExtensions(&spec); err != nil {
		return 2, err
	}
	if command == "image" && len(spec.ExtensionPaths) > 0 {
		return 2, fmt.Errorf("scratch images do not support native extensions")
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
	if !*noSync && !(spec.FastCGI && fpm.IsChild()) {
		if status, err := mod.Sync(ctx, *root); err != nil || status != 0 {
			return status, err
		}
	}
	if command == "image" {
		if spec.FastCGI {
			spec.Addr = ":9000"
		} else if spec.HTTP {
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
	if spec.HasExtensions() {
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
