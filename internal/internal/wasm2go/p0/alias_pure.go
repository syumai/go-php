//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn906 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn906
func Fn906(*base.Module, int64, int64, int64) int64

//go:linkname Fn910 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn910
func Fn910(*base.Module, int64, int64) int64

//go:linkname Fn921 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn921
func Fn921(*base.Module) int32

//go:linkname Fn931 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn931
func Fn931(*base.Module, int32)

//go:linkname Fn936 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn936
func Fn936(*base.Module, int32, int32) int32

//go:linkname Fn939 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn939
func Fn939(*base.Module, int32) int32

//go:linkname Fn1064 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn1064
func Fn1064(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1068 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1068
func Fn1068(*base.Module, int32, int32, int32)

//go:linkname Fn1069 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1069
func Fn1069(*base.Module, int32, int32, int32)

//go:linkname Fn1070 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn1070
func Fn1070(*base.Module, int32) int32

//go:linkname Fn1071 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn1071
func Fn1071(*base.Module, int32, int32) int64

//go:linkname Fn1072 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1072
func Fn1072(*base.Module, int32, int32, int32) int64

//go:linkname Fn1073 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn1073
func Fn1073(*base.Module, int32, int32, int32) int64

//go:linkname Fn1074 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1074
func Fn1074(*base.Module, int32, int32) int64

//go:linkname Fn1076 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn1076
func Fn1076(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1077 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn1077
func Fn1077(*base.Module, int32) int64

//go:linkname Fn1080 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn1080
func Fn1080(*base.Module, int32) int32

//go:linkname Fn1081 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1081
func Fn1081(*base.Module, int32) int32

//go:linkname Fn4827 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4827
func Fn4827(*base.Module, int32)

//go:linkname Fn4849 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4849
func Fn4849(*base.Module) int32

//go:linkname Fn4873 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4873
func Fn4873(*base.Module, int32) int32

//go:linkname Fn6351 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn6351
func Fn6351(*base.Module, float64, float64) float64

//go:linkname Fn6403 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn6403
func Fn6403(*base.Module, int32, int32, int32) int32
