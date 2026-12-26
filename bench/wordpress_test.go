package main

import (
	"os"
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
			rt, err := php.NewWithConfig(ctx, mode.cfg)
			if err != nil {
				b.Fatal(err)
			}
			defer rt.Close(ctx)
			run := func() {
				r, err := rt.RunFile(ctx, "article.php")
				if err != nil || r.Status != 0 || r.Stderr != "" || r.Stdout != "6.9.1:411ee74335e73cd745d10c63fc0510c6c5f07c5a55a98ca14759ee4779e15446" {
					b.Error(r, err)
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
