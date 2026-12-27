// Go worker for the cross-runtime benchmark. Source arrives on stdin.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	php "github.com/syumai/go-php"
)

func main() {
	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		panic(err)
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	source := string(data)
	ctx := context.Background()
	var start time.Time
	for i := 0; i <= n; i++ {
		if i == 1 {
			start = time.Now()
		}
		rt, err := php.New(php.Config{})
		if err != nil {
			panic(err)
		}
		result, err := rt.Eval(ctx, "?>"+source)
		if e := rt.Close(); e != nil {
			panic(e)
		}
		if err != nil || result.Error != nil || result.Stderr != "" {
			panic(fmt.Sprint(result.Error, err, result.Stderr))
		}
		fmt.Print(result.Stdout)
	}
	fmt.Fprintln(os.Stderr, time.Since(start).Nanoseconds())
}
