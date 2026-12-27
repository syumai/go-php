//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn12115 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn12115
func Fn12115(*base.Module, int32, int32, int32) int32

//go:linkname Fn12116 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn12116
func Fn12116(*base.Module, int32, int32, int32, int32, int32) int32
