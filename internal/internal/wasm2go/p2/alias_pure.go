//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn286 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn286
func Fn286(*base.Module, int32, int32) float64

//go:linkname Fn389 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn389
func Fn389(*base.Module, int32)

//go:linkname Fn407 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn407
func Fn407(*base.Module, int32, int32)

//go:linkname Fn409 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn409
func Fn409(*base.Module, int32) int32

//go:linkname Fn410 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn410
func Fn410(*base.Module, int32)

//go:linkname Fn496 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn496
func Fn496(*base.Module)

//go:linkname Fn498 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn498
func Fn498(*base.Module, int32, int32, int32) int32

//go:linkname Fn519 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn519
func Fn519(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn523 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn523
func Fn523(*base.Module)

//go:linkname Fn566 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn566
func Fn566(*base.Module, int32) int32

//go:linkname Fn628 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn628
func Fn628(*base.Module, int32)

//go:linkname Fn643 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn643
func Fn643(*base.Module) int32

//go:linkname Fn644 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn644
func Fn644(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn646 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn646
func Fn646(*base.Module, int32)

//go:linkname Fn647 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn647
func Fn647(*base.Module, int32)

//go:linkname Fn648 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn648
func Fn648(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn649 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn649
func Fn649(*base.Module, int32) int32

//go:linkname Fn650 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn650
func Fn650(*base.Module, int32)

//go:linkname Fn660 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn660
func Fn660(*base.Module, int32, int32)

//go:linkname Fn661 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn661
func Fn661(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn668 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn668
func Fn668(*base.Module, int32, int32, int32)

//go:linkname Fn678 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn678
func Fn678(*base.Module, int32, int32) int32

//go:linkname Fn685 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn685
func Fn685(*base.Module, int32, int32, int32) int32

//go:linkname Fn4370 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4370
func Fn4370(*base.Module, int32, int32, int32)

//go:linkname Fn4551 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn4551
func Fn4551(*base.Module, int32)

//go:linkname Fn4832 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4832
func Fn4832(*base.Module, int32)

//go:linkname Fn4854 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4854
func Fn4854(*base.Module) int32

//go:linkname Fn4878 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4878
func Fn4878(*base.Module, int32) int32

//go:linkname Fn4882 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4882
func Fn4882(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4883 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4883
func Fn4883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4887 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4887
func Fn4887(*base.Module, int32, int32) int32

//go:linkname Fn6328 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn6328
func Fn6328(*base.Module, int32) int32

//go:linkname Fn6407 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn6407
func Fn6407(*base.Module, int32, int32, int32) int32
