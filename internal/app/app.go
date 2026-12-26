// Package app is shared by gphp and generated executables.
package app

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/phpintl"
)

type Spec struct {
	Entry                                    string
	HTTP, Test, Verbose, ReadOnly, Collation bool
	Addr                                     string
	Jobs                                     int
	Tests                                    []string
}

func Main(data, config string) {
	code, err := embedded(data, config)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}

func embedded(data, config string) (int, error) {
	var s Spec
	if err := json.Unmarshal([]byte(config), &s); err != nil {
		return 1, err
	}
	files, err := zip.NewReader(strings.NewReader(data), int64(len(data)))
	if err != nil {
		return 1, err
	}
	args := os.Args[1:]
	if s.Test || s.HTTP {
		f := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
		if s.Test {
			s.TestFlags(f)
		} else {
			s.HTTPFlags(f)
		}
		f.Parse(args)
		args = f.Args()
	}
	return s.Execute(context.Background(), "", files, args)
}

func cliConfig() php.Config {
	return php.Config{Env: append(os.Environ(), "GPHP_CLI=1"), Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
}

func (s Spec) Eval(ctx context.Context, root, code string, args []string) (int, error) {
	c := cliConfig()
	c.Root = root
	rt, err := php.NewWithConfig(ctx, c)
	if err != nil {
		return 1, err
	}
	defer rt.Close(ctx)
	if s.Collation {
		if err := phpintl.EnableCollation(rt); err != nil {
			return 1, err
		}
	}
	var b strings.Builder
	b.WriteString("<?php $argv=['-',")
	for _, v := range args {
		fmt.Fprintf(&b, "base64_decode('%s'),", base64.StdEncoding.EncodeToString([]byte(v)))
	}
	b.WriteString("];$argc=count($argv);$_SERVER['argv']=$argv;$_SERVER['argc']=$argc;define('STDIN',fopen('php://stdin','rb'));define('STDOUT',fopen('php://output','wb'));define('STDERR',fopen('php://stderr','wb'));?>")
	return printResult(rt.Run(ctx, b.String()+code))
}

func printResult(res php.Result, err error) (int, error) {
	fmt.Print(res.Stdout)
	fmt.Fprint(os.Stderr, res.Stderr)
	return res.ExitCode(), err
}

func (s Spec) Execute(ctx context.Context, root string, files fs.FS, args []string) (int, error) {
	c := cliConfig()
	if s.HTTP {
		c = php.Config{Env: os.Environ()}
	}
	if s.HTTP && s.ReadOnly {
		if files == nil {
			files = os.DirFS(root)
		}
		image, err := php.PrepareFS(ctx, files)
		if err != nil {
			return 1, err
		}
		c.Image = image
	} else {
		c.Root, c.FS = root, files
	}
	rt, err := php.NewWithConfig(ctx, c)
	if err != nil {
		return 1, err
	}
	defer rt.Close(ctx)
	if s.Collation {
		if err := phpintl.EnableCollation(rt); err != nil {
			return 1, err
		}
	}
	switch {
	case s.HTTP:
		if len(args) > 0 {
			return 1, fmt.Errorf("unexpected HTTP argument %q", args[0])
		}
		return 0, s.serve(rt)
	case s.Test:
		if len(args) > 0 {
			return 1, fmt.Errorf("unexpected test argument %q", args[0])
		}
		return s.runTests(ctx, rt)
	default:
		return printResult(rt.RunFile(ctx, s.Entry, args...))
	}
}
