//go:build !amd64 && (!arm64 || go1.27)

package p2

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn288 github.com/syumai/go-php/internal/internal/wasm2go/p11.Fn288
func Fn288(*base.Module, int32, int32) float64

//go:linkname Fn394 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn394
func Fn394(*base.Module, int32)

//go:linkname Fn414 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn414
func Fn414(*base.Module, int32, int32)

//go:linkname Fn416 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn416
func Fn416(*base.Module, int32) int32

//go:linkname Fn417 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn417
func Fn417(*base.Module, int32)

//go:linkname Fn504 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn504
func Fn504(*base.Module)

//go:linkname Fn506 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn506
func Fn506(*base.Module, int32, int32, int32) int32

//go:linkname Fn527 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn527
func Fn527(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn531 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn531
func Fn531(*base.Module)

//go:linkname Fn576 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn576
func Fn576(*base.Module, int32) int32

//go:linkname Fn638 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn638
func Fn638(*base.Module, int32)

//go:linkname Fn654 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn654
func Fn654(*base.Module) int32

//go:linkname Fn655 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn655
func Fn655(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn657 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn657
func Fn657(*base.Module, int32)

//go:linkname Fn658 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn658
func Fn658(*base.Module, int32)

//go:linkname Fn659 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn659
func Fn659(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn660 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn660
func Fn660(*base.Module, int32) int32

//go:linkname Fn661 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn661
func Fn661(*base.Module, int32)

//go:linkname Fn671 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn671
func Fn671(*base.Module, int32, int32)

//go:linkname Fn672 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn672
func Fn672(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn679 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn679
func Fn679(*base.Module, int32, int32, int32)

//go:linkname Fn689 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn689
func Fn689(*base.Module, int32, int32) int32

//go:linkname Fn696 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn696
func Fn696(*base.Module, int32, int32, int32) int32

//go:linkname Fn4464 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4464
func Fn4464(*base.Module, int32, int32, int32)

//go:linkname Fn4646 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4646
func Fn4646(*base.Module, int32)

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4930
func Fn4930(*base.Module, int32)

//go:linkname Fn4952 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4952
func Fn4952(*base.Module) int32

//go:linkname Fn4978 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4978
func Fn4978(*base.Module, int32) int32

//go:linkname Fn4983 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4983
func Fn4983(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4984 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4984
func Fn4984(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4988 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4988
func Fn4988(*base.Module, int32, int32) int32

//go:linkname Fn10497 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn10497
func Fn10497(*base.Module, int32) int32

//go:linkname Fn10580 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn10580
func Fn10580(*base.Module, int32, int32, int32) int32
