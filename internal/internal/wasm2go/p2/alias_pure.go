//go:build !amd64 && (!arm64 || go1.27)

package p2

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn289 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn289
func Fn289(*base.Module, int32, int32) float64

//go:linkname Fn395 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn395
func Fn395(*base.Module, int32)

//go:linkname Fn415 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn415
func Fn415(*base.Module, int32, int32)

//go:linkname Fn417 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn417
func Fn417(*base.Module, int32) int32

//go:linkname Fn418 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn418
func Fn418(*base.Module, int32)

//go:linkname Fn505 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn505
func Fn505(*base.Module)

//go:linkname Fn507 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn507
func Fn507(*base.Module, int32, int32, int32) int32

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn528
func Fn528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn532 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn532
func Fn532(*base.Module)

//go:linkname Fn577 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn577
func Fn577(*base.Module, int32) int32

//go:linkname Fn639 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn639
func Fn639(*base.Module, int32)

//go:linkname Fn655 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn655
func Fn655(*base.Module) int32

//go:linkname Fn656 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn656
func Fn656(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn658 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn658
func Fn658(*base.Module, int32)

//go:linkname Fn659 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn659
func Fn659(*base.Module, int32)

//go:linkname Fn660 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn660
func Fn660(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn661 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn661
func Fn661(*base.Module, int32) int32

//go:linkname Fn662 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn662
func Fn662(*base.Module, int32)

//go:linkname Fn678 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn678
func Fn678(*base.Module, int32, int32, int32)

//go:linkname Fn4499 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4499
func Fn4499(*base.Module, int32, int32, int32)

//go:linkname Fn4681 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4738 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn4738
func Fn4738(*base.Module, int32, int32) int32

//go:linkname Fn4769 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn4769
func Fn4769(*base.Module, int32, int32) int32

//go:linkname Fn4966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4966
func Fn4966(*base.Module, int32)

//go:linkname Fn4988 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4988
func Fn4988(*base.Module) int32

//go:linkname Fn5014 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5014
func Fn5014(*base.Module, int32) int32

//go:linkname Fn5019 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5019
func Fn5019(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5020 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5020
func Fn5020(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5024 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5024
func Fn5024(*base.Module, int32, int32) int32

//go:linkname Fn18479 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn18479
func Fn18479(*base.Module, int32) int32

//go:linkname Fn18569 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18569
func Fn18569(*base.Module, int32, int32, int32) int32
