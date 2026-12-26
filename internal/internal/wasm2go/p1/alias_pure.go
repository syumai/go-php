//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn4976 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn4976
func Fn4976(*base.Module, int32, int32, int32) int32

//go:linkname Fn4977 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn4977
func Fn4977(*base.Module, int32, int32, int32, int32, int32) int32
