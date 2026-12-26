package php_test

import (
	"runtime"
	"strings"
	"testing"

	php "github.com/syumai/go-php"
)

func BenchmarkRun(b *testing.B) {
	for _, tc := range []struct{ name, src, out string }{
		{"Large", "<?php /*" + strings.Repeat("x", 1<<20) + "*/echo 42;", "42"},
		{"Echo", "<?= 42 ?>", "42"},
		{"Loop", "<?php $s=0;for($i=0;$i<10000;$i++)$s+=$i;echo $s;", "49995000"},
		{"Fib", "<?php function f($n){return $n<2?$n:f($n-1)+f($n-2);}echo f(18);", "2584"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ctx := b.Context()
			rt, err := php.New(ctx)
			if err != nil {
				b.Fatal(err)
			}
			defer rt.Close(ctx)
			run := func() {
				r, err := rt.Run(ctx, tc.src)
				if err != nil || r.Status != 0 || r.Stdout != tc.out || r.Stderr != "" {
					b.Fatal(r, err)
				}
			}
			run()
			b.ReportAllocs()
			for b.Loop() {
				run()
			}
		})
	}
}

// Run this test alone in a fresh test process to include image decompression.
func TestRunFootprint(t *testing.T) {
	ctx := t.Context()
	rt, err := php.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(ctx)
	for i := 1; i <= 2; i++ {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		result, err := rt.Run(ctx, "<?= 42 ?>")
		runtime.ReadMemStats(&after)
		if err != nil || result.Status != 0 || result.Stdout != "42" {
			t.Fatal(result, err)
		}
		t.Logf("request %d: %d Go heap bytes allocated", i, after.TotalAlloc-before.TotalAlloc)
	}
}
