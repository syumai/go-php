package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn5533 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5533
func Fn5533(*base.Module, int32, int32, int32) int32

//go:linkname Fn5534 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn5534
func Fn5534(*base.Module, int32, int32, int32, int32, int32) int32
