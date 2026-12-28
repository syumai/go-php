package gphp

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/syumai/go-php/internal/app"
)

// Keep interpreter switches separate from the project build flags.
type phpFlags struct {
	code, file                     string
	inline, modules, version, lint bool
}

func (p *phpFlags) register(f *flag.FlagSet) {
	f.Func("r", "evaluate PHP code without tags", func(code string) error { p.inline = true; p.code = code; return nil })
	f.StringVar(&p.file, "f", "", "execute a PHP file")
	f.BoolVar(&p.modules, "m", false, "list loaded PHP modules")
	f.BoolVar(&p.version, "v", false, "print the PHP version")
	f.BoolVar(&p.lint, "l", false, "check syntax without executing the file")
}

func (p phpFlags) check() error {
	count := 0
	for _, set := range []bool{p.inline, p.file != "", p.modules, p.version, p.lint} {
		if set {
			count++
		}
	}
	if count > 1 {
		return fmt.Errorf("choose one of -r, -f, -m, -v or -l")
	}
	return nil
}

// TOKEN_PARSE invokes the parser on the source without including it.
func lintPHP(ctx context.Context, spec app.Spec, root string, file string) (int, error) {
	const lint = `<?php
$name = $argv[1];
$source = file_get_contents($name);
if ($source === false) exit(1);
try {
    token_get_all($source, TOKEN_PARSE);
} catch (ParseError $e) {
    fwrite(STDERR, $name.":".$e->getLine().": ".$e->getMessage().PHP_EOL);
    exit(1);
}
echo "No syntax errors detected in ", $name, PHP_EOL;`
	return evalPHP(ctx, spec, root, lint, []string{file})
}

func stdinPHP(ctx context.Context, spec app.Spec, root string, args []string) (int, error) {
	if len(args) > 0 {
		args = args[1:]
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 16<<20+1))
	if err != nil {
		return 1, err
	}
	return evalPHP(ctx, spec, root, string(b), args)
}

func evalPHP(ctx context.Context, spec app.Spec, root, source string, args []string) (int, error) {
	if spec.PECL || len(spec.ExtensionPaths) > 0 {
		spec.EvalSource = &source
		return runExtensions(ctx, root, spec, args)
	}
	return spec.Eval(ctx, root, source, args)
}
