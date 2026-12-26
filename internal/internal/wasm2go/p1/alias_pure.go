//go:build !arm64 && !amd64

package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn4700 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn4700
func Fn4700(*base.Module, int32, int32, int32) int32

//go:linkname Fn4701 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn4701
func Fn4701(*base.Module, int32, int32, int32, int32, int32) int32
