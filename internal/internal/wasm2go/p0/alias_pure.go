//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn450 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn450
func Fn450(*base.Module, int64, int64, int64) int64

//go:linkname Fn454 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn454
func Fn454(*base.Module, int64, int64) int64

//go:linkname Fn487 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn487
func Fn487(*base.Module) int32

//go:linkname Fn497 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn497
func Fn497(*base.Module, int32)

//go:linkname Fn502 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn502
func Fn502(*base.Module, int32, int32) int32

//go:linkname Fn593 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn593
func Fn593(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn597 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn597
func Fn597(*base.Module, int32, int32, int32)

//go:linkname Fn598 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn598
func Fn598(*base.Module, int32, int32, int32)

//go:linkname Fn600 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn600
func Fn600(*base.Module, int32) int32

//go:linkname Fn601 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn601
func Fn601(*base.Module, int32) int32

//go:linkname Fn602 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn602
func Fn602(*base.Module, int32, int32) int64

//go:linkname Fn603 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn603
func Fn603(*base.Module, int32, int32, int32) int64

//go:linkname Fn604 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn604
func Fn604(*base.Module, int32, int32, int32) int64

//go:linkname Fn605 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn605
func Fn605(*base.Module, int32, int32) int64

//go:linkname Fn607 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn607
func Fn607(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn608 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn608
func Fn608(*base.Module, int32) int64

//go:linkname Fn611 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn611
func Fn611(*base.Module, int32) int32

//go:linkname Fn612 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn612
func Fn612(*base.Module, int32) int32

//go:linkname Fn4586 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4586
func Fn4586(*base.Module) int32

//go:linkname Fn4609 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4609
func Fn4609(*base.Module, int32) int32

//go:linkname Fn4610 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4610
func Fn4610(*base.Module, int32)

//go:linkname Fn6078 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn6078
func Fn6078(*base.Module, float64, float64) float64

//go:linkname Fn6130 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn6130
func Fn6130(*base.Module, int32, int32, int32) int32
