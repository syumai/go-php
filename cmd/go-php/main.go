package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	php "github.com/syumai/go-php"
)

func main() { os.Exit(run()) }

func run() int {
	timeout := flag.Duration("timeout", 5*time.Second, "PHP execution timeout")
	flag.Parse()
	if flag.NArg() > 1 {
		fmt.Fprintln(os.Stderr, "usage: go-php [-timeout 5s] [file.php]")
		return 2
	}
	var src []byte
	var err error
	if flag.NArg() == 1 {
		src, err = os.ReadFile(flag.Arg(0))
	} else {
		src, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctx := context.Background()
	rt, err := php.New(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer rt.Close(ctx)
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	res, err := rt.Run(ctx, string(src))
	fmt.Print(res.Stdout)
	fmt.Fprint(os.Stderr, res.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if res.Status != 0 {
		return 1
	}
	return 0
}
