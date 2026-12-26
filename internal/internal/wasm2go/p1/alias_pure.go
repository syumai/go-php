//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn4971 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn4971
func Fn4971(*base.Module, int32, int32, int32) int32

//go:linkname Fn4972 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn4972
func Fn4972(*base.Module, int32, int32, int32, int32, int32) int32
