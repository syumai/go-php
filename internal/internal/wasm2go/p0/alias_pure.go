//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn957 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn957
func Fn957(*base.Module, int64, int64, int64) int64

//go:linkname Fn961 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn961
func Fn961(*base.Module, int64, int64) int64

//go:linkname Fn972 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn972
func Fn972(*base.Module) int32

//go:linkname Fn982 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn982
func Fn982(*base.Module, int32)

//go:linkname Fn987 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn987
func Fn987(*base.Module, int32, int32) int32

//go:linkname Fn990 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn990
func Fn990(*base.Module, int32) int32

//go:linkname Fn1030 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn1030
func Fn1030(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1034 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn1034
func Fn1034(*base.Module, int32, int32, int32)

//go:linkname Fn1035 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn1035
func Fn1035(*base.Module, int32, int32, int32)

//go:linkname Fn1036 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn1036
func Fn1036(*base.Module, int32) int32

//go:linkname Fn1037 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn1037
func Fn1037(*base.Module, int32, int32) int64

//go:linkname Fn1038 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn1038
func Fn1038(*base.Module, int32, int32, int32) int64

//go:linkname Fn1039 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1039
func Fn1039(*base.Module, int32, int32, int32) int64

//go:linkname Fn1040 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn1040
func Fn1040(*base.Module, int32, int32) int64

//go:linkname Fn1042 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn1042
func Fn1042(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn1043 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn1043
func Fn1043(*base.Module, int32) int64

//go:linkname Fn1046 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn1046
func Fn1046(*base.Module, int32) int32

//go:linkname Fn1047 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn1047
func Fn1047(*base.Module, int32) int32

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4930
func Fn4930(*base.Module, int32)

//go:linkname Fn4952 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4952
func Fn4952(*base.Module) int32

//go:linkname Fn4978 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4978
func Fn4978(*base.Module, int32) int32

//go:linkname Fn10526 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn10526
func Fn10526(*base.Module, float64, float64) float64

//go:linkname Fn10582 github.com/syumai/go-php/internal/internal/wasm2go/p50.Fn10582
func Fn10582(*base.Module, int32, int32, int32) int32
