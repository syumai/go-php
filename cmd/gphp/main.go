package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/syumai/go-php/internal/app"
)

const usage = `gphp runs PHP applications on the embedded Go interpreter.

  gphp run [-timeout duration] [-root dir] script.php [args...]
  gphp run [-r code | -] [args...]
  gphp build [-root dir] [-o output] script.php
  gphp test [-root dir] [-v] [-j N] [-c -o output] [paths...]
  gphp http run [-readonly] [-root dir] [-addr localhost:8080] public/index.php
  gphp http build [-readonly] [-root dir] [-o output] public/index.php
  gphp image build [-http] [-push] -t tag script.php
  gphp get package[:version]...
  gphp mod tidy | download [--locked] [--no-dev]
  gphp clean -modcache
  gphp licenses [-strict] [-binary executable]
  gphp version`

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "gphp:", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	if len(args) == 0 {
		fmt.Println(usage)
		return 2, nil
	}
	ctx := context.Background()
	command, args := args[0], args[1:]
	var spec app.Spec
	switch command {
	case "help", "-h", "--help":
		fmt.Println(usage)
		return 0, nil
	case "licenses":
		return 0, licenses(args, os.Stdout)
	case "version", "-v":
		return spec.Eval(ctx, ".", "<?= 'PHP ', PHP_VERSION, PHP_EOL ?>", nil)
	case "clean":
		if len(args) != 1 || args[0] != "-modcache" {
			return 2, fmt.Errorf("expected clean -modcache")
		}
		dir, err := composerCache()
		if err != nil {
			return 1, err
		}
		if err := os.RemoveAll(dir); err != nil {
			return 1, err
		}
		if _, err := exec.LookPath("composer"); err == nil {
			return 0, composer("clear-cache", nil)
		}
		return 0, nil
	case "get":
		return 0, composer("require", args)
	case "mod":
		if len(args) > 0 && args[0] == "download" {
			return download(ctx, args[1:])
		}
		if len(args) == 1 && args[0] == "tidy" {
			return 0, composer("update", nil)
		}
		return 2, fmt.Errorf("expected mod tidy or mod download")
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
	root := f.String("root", "", "application root")
	var out, code, tag string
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
		f.StringVar(&code, "r", "", "evaluate PHP code without tags")
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0, nil
		}
		return 2, err
	}
	args = f.Args()
	if timeout < 0 {
		return 2, fmt.Errorf("-timeout cannot be negative")
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	if command == "run" && !spec.HTTP {
		if *root == "" && (code != "" || len(args) == 0 || args[0] == "-") {
			*root = "."
		}
		if code != "" {
			return spec.Eval(ctx, *root, "<?php "+code, args)
		}
		if len(args) == 0 || args[0] == "-" {
			if len(args) > 0 {
				args = args[1:]
			}
			b, err := io.ReadAll(io.LimitReader(os.Stdin, 16<<20+1))
			if err != nil {
				return 1, err
			}
			return spec.Eval(ctx, *root, string(b), args)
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
	if command == "image" {
		if tag == "" || len(args) != 0 {
			return 2, fmt.Errorf("expected -t tag and a single entry point")
		}
		if spec.HTTP {
			spec.Addr = ":8080"
		}
		return 0, imageBuild(*root, tag, push, spec)
	}
	if command == "build" || compile {
		if len(args) > 0 {
			return 2, fmt.Errorf("pass arguments to the built program")
		}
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
	if out != "" {
		return 2, fmt.Errorf("-o requires -c")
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

func composer(action string, args []string) error {
	cmd := exec.Command("composer", append([]string{action}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
