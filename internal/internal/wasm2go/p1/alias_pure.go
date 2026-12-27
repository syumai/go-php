//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn12145 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn12145
func Fn12145(*base.Module, int32, int32, int32) int32

//go:linkname Fn12146 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn12146
func Fn12146(*base.Module, int32, int32, int32, int32, int32) int32
