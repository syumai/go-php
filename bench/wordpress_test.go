package main

import (
	"os"
	"strings"
	"testing"

	php "github.com/syumai/go-php"
)

func BenchmarkWordPress(b *testing.B) {
	ctx := b.Context()
	src := os.DirFS(".work/wordpress")
	if _, err := os.Stat(".work/wordpress/article.php"); err != nil {
		b.Skip("run make bench-wordpress first")
	}
	b.Run("Prepare", func(b *testing.B) {
		for b.Loop() {
			if _, err := php.PrepareFS(ctx, src); err != nil {
				b.Fatal(err)
			}
		}
	})
	image, err := php.PrepareFS(ctx, src)
	if err != nil {
		b.Fatal(err)
	}
	for _, mode := range []struct {
		name string
		cfg  php.Config
	}{
		{"Disk", php.Config{Root: ".work/wordpress"}},
		{"Copy", php.Config{FS: src}},
		{"Image", php.Config{Image: image}},
		{"ImageParallel", php.Config{Image: image}},
	} {
		b.Run(mode.name, func(b *testing.B) {
			run := func() {
				var out, diag strings.Builder
				cfg := mode.cfg
				cfg.Stdout, cfg.Stderr = &out, &diag
				rt, err := php.New(cfg)
				if err != nil {
					b.Error(err)
					return
				}
				err = rt.RunFile(ctx, "article.php", nil)
				closeErr := rt.Close()
				if err != nil || closeErr != nil || diag.Len() != 0 || out.String() != "6.9.1:411ee74335e73cd745d10c63fc0510c6c5f07c5a55a98ca14759ee4779e15446" {
					b.Error(out.String(), diag.String(), err, closeErr)
				}
			}
			run()
			b.ResetTimer()
			if mode.name == "ImageParallel" {
				b.RunParallel(func(pb *testing.PB) {
					for pb.Next() {
						run()
					}
				})
			} else {
				for range b.N {
					run()
				}
			}
		})
	}
}
