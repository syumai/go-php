// Package app is shared by gphp and generated executables.
package app

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/ext"
	"github.com/syumai/go-php/internal"
	"github.com/syumai/go-php/internal/fpm"
)

// Spec is the execution plan shared by gphp and the generated program.
// Build inputs and executable Go factories never enter the JSON payload.
type Spec struct {
	Entry     string
	MaxMemory uint64
	ReadOnly  bool

	// Extension runners reference the source tree instead of packaging it.
	Builtins, ExtensionPaths []string      `json:"-"`
	Extensions               []ext.Factory `json:"-"`
	EvalSource               *string       `json:",omitempty"`
	DiskRoot                 string        `json:",omitempty"`

	HTTP, FastCGI, Stream bool
	Addr                  string
	Workers               int
	Pool                  fpm.Config

	Test, Verbose, Isolate, PHPUnit, JSON bool
	Jobs                                  int
	TestPattern                           string
	TestTimeout                           time.Duration
	Tests                                 []string
}

func (s *Spec) MemoryFlag(f *flag.FlagSet) {
	f.Func("memory-mib", "per-interpreter linear memory ceiling in MiB (zero uses 256)", func(value string) error {
		n, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return err
		}
		if _, err := internal.MemoryLimit(n << 20); err != nil {
			return err
		}
		s.MaxMemory = n << 20
		return nil
	})
}

func (s Spec) HasExtensions() bool { return len(s.ExtensionPaths)+len(s.Builtins) > 0 }

func Main(data, config string, extensions []ext.Factory) {
	code, err := embedded(data, config, extensions)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}

func embedded(data, config string, extensions []ext.Factory) (int, error) {
	s := Spec{Extensions: extensions}
	if err := json.Unmarshal([]byte(config), &s); err != nil {
		return 1, err
	}
	if s.DiskRoot != "" {
		if s.EvalSource != nil {
			return s.Eval(context.Background(), s.DiskRoot, *s.EvalSource, os.Args[1:])
		}
		return s.Execute(context.Background(), s.DiskRoot, nil, os.Args[1:])
	}
	files, err := zip.NewReader(strings.NewReader(data), int64(len(data)))
	if err != nil {
		return 1, err
	}
	args := os.Args[1:]
	if s.Test || s.HTTP {
		f := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
		s.MemoryFlag(f)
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
	c.MaxMemory = s.MaxMemory
	c.Extensions = s.Extensions
	var b strings.Builder
	b.WriteString("$argv=['-',")
	for _, v := range args {
		fmt.Fprintf(&b, "base64_decode('%s'),", base64.StdEncoding.EncodeToString([]byte(v)))
	}
	b.WriteString("];$argc=count($argv);$_SERVER['argv']=$argv;$_SERVER['argc']=$argc;define('STDIN',fopen('php://stdin','rb'));define('STDOUT',fopen('php://output','wb'));define('STDERR',fopen('php://stderr','wb'));?>")
	return s.executePHP(ctx, c, func(p *php.PHP) error {
		result, err := p.Eval(ctx, b.String()+code)
		fmt.Print(result.Stdout)
		fmt.Fprint(os.Stderr, result.Stderr)
		if result.Error != nil {
			return result.Error
		}
		return err
	})
}

func (s Spec) executePHP(ctx context.Context, c php.Config, run func(*php.PHP) error) (int, error) {
	if err := ctx.Err(); err != nil {
		return 1, err
	}
	p, err := php.New(c)
	if err != nil {
		return 1, err
	}
	err = run(p)
	if closeErr := p.Close(); err == nil {
		err = closeErr
	}
	if code, ok := php.ExitCode(err); ok {
		return code, nil
	}
	var guest *php.PHPError
	if errors.As(err, &guest) {
		return 1, nil // Already written to stderr.
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

func (s Spec) Execute(ctx context.Context, root string, files fs.FS, args []string) (int, error) {
	if s.FastCGI && !fpm.IsChild() {
		if len(args) > 0 {
			return 1, fmt.Errorf("unexpected FastCGI argument %q", args[0])
		}
		return 0, s.serveFastCGI()
	}
	if s.Test && len(args) > 0 {
		return 1, fmt.Errorf("unexpected test argument %q", args[0])
	}
	if s.Test && s.Isolate {
		name := os.Getenv(testChildKey)
		if name == "" {
			// Only the child should mount files and initialize PHP.
			return s.runTests(ctx, php.Config{})
		}
		if err := s.selectChild(name); err != nil {
			return 1, err
		}
	}
	if s.FastCGI && s.Pool.PoolImage {
		image := os.NewFile(5, "pool image")
		defer image.Close()
		if err := internal.UsePoolImage(image); err != nil {
			return 1, err
		}
	}
	c := cliConfig()
	if s.HTTP {
		// The server inherits the host temporary directory, which usually
		// has no corresponding path inside the application mount. Let the
		// runtime provision its per-request /tmp for multipart uploads.
		c = php.Config{}
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, "TMPDIR=") {
				c.Env = append(c.Env, entry)
			}
		}
	}
	c.MaxMemory = s.MaxMemory
	c.Extensions = s.Extensions
	if (s.HTTP || s.Test) && s.ReadOnly {
		if files == nil {
			files = os.DirFS(root)
		}
		image, err := php.PrepareFS(ctx, files)
		if err != nil {
			return 1, err
		}
		c.Image = image
	} else {
		if files != nil && (s.HTTP || s.Test && !s.Isolate && len(s.Tests) > 1) {
			packed, err := internal.PreparePacked(ctx, files)
			if err != nil {
				return 1, err
			}
			files = packed
		}
		c.Root, c.FS = root, files
	}
	switch {
	case s.HTTP:
		if len(args) > 0 {
			return 1, fmt.Errorf("unexpected HTTP argument %q", args[0])
		}
		return 0, s.serve(c, root)
	case s.Test:
		if s.Isolate {
			code, err := s.testScript(ctx, c, s.Entry)
			if errors.Is(err, skipped) {
				fmt.Fprintln(os.Stderr, err)
				return skipCode, nil
			}
			return code, err
		}
		return s.runTests(ctx, c)
	default:
		return s.executePHP(ctx, c, func(p *php.PHP) error { return p.RunFile(ctx, s.Entry, args) })
	}
}
