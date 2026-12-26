//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn910 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn910
func Fn910(*base.Module, int64, int64, int64) int64

//go:linkname Fn914 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn914
func Fn914(*base.Module, int64, int64) int64

//go:linkname Fn925 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn925
func Fn925(*base.Module) int32

//go:linkname Fn935 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn935
func Fn935(*base.Module, int32)

//go:linkname Fn940 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn940
func Fn940(*base.Module, int32, int32) int32

//go:linkname Fn943 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn943
func Fn943(*base.Module, int32) int32

//go:linkname Fn1068 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn1068
func Fn1068(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1072 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1072
func Fn1072(*base.Module, int32, int32, int32)

//go:linkname Fn1073 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1073
func Fn1073(*base.Module, int32, int32, int32)

//go:linkname Fn1074 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn1074
func Fn1074(*base.Module, int32) int32

//go:linkname Fn1075 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn1075
func Fn1075(*base.Module, int32, int32) int64

//go:linkname Fn1076 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1076
func Fn1076(*base.Module, int32, int32, int32) int64

//go:linkname Fn1077 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn1077
func Fn1077(*base.Module, int32, int32, int32) int64

//go:linkname Fn1078 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1078
func Fn1078(*base.Module, int32, int32) int64

//go:linkname Fn1080 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn1080
func Fn1080(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1081 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn1081
func Fn1081(*base.Module, int32) int64

//go:linkname Fn1084 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn1084
func Fn1084(*base.Module, int32) int32

//go:linkname Fn1085 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1085
func Fn1085(*base.Module, int32) int32

//go:linkname Fn4832 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4832
func Fn4832(*base.Module, int32)

//go:linkname Fn4854 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4854
func Fn4854(*base.Module) int32

//go:linkname Fn4878 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4878
func Fn4878(*base.Module, int32) int32

//go:linkname Fn6357 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn6357
func Fn6357(*base.Module, float64, float64) float64

//go:linkname Fn6409 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn6409
func Fn6409(*base.Module, int32, int32, int32) int32
