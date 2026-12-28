// Command gphp runs, tests and packages PHP applications using go-php.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/syumai/go-php/internal/gphp"
)

func main() {
	code, err := gphp.Run(context.Background(), os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "gphp:", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}
