package php_test

import (
	"context"
	"strings"
	"testing"

	php "github.com/syumai/go-php"
)

// One PHP evaluation makes a round trip like an application fetching a row.
func BenchmarkBinding(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
	}{{"Small", 32}, {"Large", 64 << 10}} {
		b.Run(tc.name, func(b *testing.B) {
			p, err := php.New(php.Config{})
			if err != nil {
				b.Fatal(err)
			}
			defer p.Close()
			v := php.ValueOf(strings.Repeat("a", tc.size))
			if err := p.Bind("fetch_row", func(_ context.Context, args []php.Value) (php.Value, error) {
				if len(args) != 1 {
					b.Fatal("expected key")
				}
				return v, nil
			}); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				r, err := p.Eval(b.Context(), "echo fetch_row('settings');")
				if err != nil || r.Error != nil || len(r.Stdout) != tc.size {
					b.Fatal(err, r.Error, len(r.Stdout))
				}
			}
		})
	}
}
