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
	rt, err := php.New(ctx)
	if err != nil {
		panic(err)
	}
	defer rt.Close(ctx)
	var start time.Time
	for i := 0; i <= n; i++ {
		if i == 1 {
			start = time.Now()
		}
		result, err := rt.Run(ctx, source)
		if err != nil || result.Status != 0 || result.Stderr != "" {
			panic(fmt.Sprint(result.Status, err, result.Stderr))
		}
		fmt.Print(result.Stdout)
	}
	fmt.Fprintln(os.Stderr, time.Since(start).Nanoseconds())
}
