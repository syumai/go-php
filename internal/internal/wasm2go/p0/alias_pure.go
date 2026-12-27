//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn962 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn962
func Fn962(*base.Module, int64, int64, int64) int64

//go:linkname Fn966 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn966
func Fn966(*base.Module, int64, int64) int64

//go:linkname Fn977 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn977
func Fn977(*base.Module) int32

//go:linkname Fn987 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn987
func Fn987(*base.Module, int32)

//go:linkname Fn992 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn992
func Fn992(*base.Module, int32, int32) int32

//go:linkname Fn995 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn995
func Fn995(*base.Module, int32) int32

//go:linkname Fn1035 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn1035
func Fn1035(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1039 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn1039
func Fn1039(*base.Module, int32, int32, int32)

//go:linkname Fn1040 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn1040
func Fn1040(*base.Module, int32, int32, int32)

//go:linkname Fn1041 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn1041
func Fn1041(*base.Module, int32) int32

//go:linkname Fn1042 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn1042
func Fn1042(*base.Module, int32, int32) int64

//go:linkname Fn1043 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn1043
func Fn1043(*base.Module, int32, int32, int32) int64

//go:linkname Fn1044 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn1044
func Fn1044(*base.Module, int32, int32, int32) int64

//go:linkname Fn1045 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn1045
func Fn1045(*base.Module, int32, int32) int64

//go:linkname Fn1047 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn1047
func Fn1047(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1048 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn1048
func Fn1048(*base.Module, int32) int64

//go:linkname Fn1051 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn1051
func Fn1051(*base.Module, int32) int32

//go:linkname Fn1052 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn1052
func Fn1052(*base.Module, int32) int32

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4936
func Fn4936(*base.Module, int32)

//go:linkname Fn4958 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4958
func Fn4958(*base.Module) int32

//go:linkname Fn4984 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn17598 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn17598
func Fn17598(*base.Module, float64, float64) float64

//go:linkname Fn17656 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn17656
func Fn17656(*base.Module, int32, int32, int32) int32
