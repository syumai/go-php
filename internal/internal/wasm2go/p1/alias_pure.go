//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn6254 github.com/syumai/go-php/internal/internal/wasm2go/p50.Fn6254
func Fn6254(*base.Module, int32, int32, int32) int32

//go:linkname Fn6255 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn6255
func Fn6255(*base.Module, int32, int32, int32, int32, int32) int32
