//go:build !amd64 && (!arm64 || go1.27)

package p2

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn289 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn289
func Fn289(*base.Module, int32, int32) float64

//go:linkname Fn395 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn395
func Fn395(*base.Module, int32)

//go:linkname Fn415 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn415
func Fn415(*base.Module, int32, int32)

//go:linkname Fn417 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn417
func Fn417(*base.Module, int32) int32

//go:linkname Fn418 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn418
func Fn418(*base.Module, int32)

//go:linkname Fn505 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn505
func Fn505(*base.Module)

//go:linkname Fn507 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn507
func Fn507(*base.Module, int32, int32, int32) int32

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn528
func Fn528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn532 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn532
func Fn532(*base.Module)

//go:linkname Fn577 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn577
func Fn577(*base.Module, int32) int32

//go:linkname Fn639 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn639
func Fn639(*base.Module, int32)

//go:linkname Fn655 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn655
func Fn655(*base.Module) int32

//go:linkname Fn656 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn656
func Fn656(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn658 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn658
func Fn658(*base.Module, int32)

//go:linkname Fn659 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn659
func Fn659(*base.Module, int32)

//go:linkname Fn660 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn660
func Fn660(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn661 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn661
func Fn661(*base.Module, int32) int32

//go:linkname Fn662 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn662
func Fn662(*base.Module, int32)

//go:linkname Fn678 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn678
func Fn678(*base.Module, int32, int32, int32)

//go:linkname Fn4469 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4469
func Fn4469(*base.Module, int32, int32, int32)

//go:linkname Fn4651 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4651
func Fn4651(*base.Module, int32)

//go:linkname Fn4708 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4708
func Fn4708(*base.Module, int32, int32) int32

//go:linkname Fn4739 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4739
func Fn4739(*base.Module, int32, int32) int32

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4936
func Fn4936(*base.Module, int32)

//go:linkname Fn4958 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4958
func Fn4958(*base.Module) int32

//go:linkname Fn4984 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4989 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4989
func Fn4989(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4990 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4990
func Fn4990(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4994 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4994
func Fn4994(*base.Module, int32, int32) int32

//go:linkname Fn17569 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn17569
func Fn17569(*base.Module, int32) int32

//go:linkname Fn17654 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn17654
func Fn17654(*base.Module, int32, int32, int32) int32
