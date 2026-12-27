//go:build !amd64 && (!arm64 || go1.27)

package p3

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn249 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn249
func Fn249(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn265 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn265
func Fn265(*base.Module, int32, int32, int32) int32

//go:linkname Fn267 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn267
func Fn267(*base.Module, int32, int32, int32)

//go:linkname Fn400 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn400
func Fn400(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn506 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn506
func Fn506(*base.Module, int32, int32, int32) int32

//go:linkname Fn537 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn537
func Fn537(*base.Module, int32) int32

//go:linkname Fn576 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn576
func Fn576(*base.Module, int32) int32

//go:linkname Fn577 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn577
func Fn577(*base.Module, int32) int32

//go:linkname Fn578 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn578
func Fn578(*base.Module, int32) int32

//go:linkname Fn579 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn580 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn580
func Fn580(*base.Module, int32) int32

//go:linkname Fn581 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn581
func Fn581(*base.Module, int32, int32) int32

//go:linkname Fn582 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn582
func Fn582(*base.Module, int32, int32) int32

//go:linkname Fn583 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn583
func Fn583(*base.Module, int32, int32, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn584
func Fn584(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn585 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn585
func Fn585(*base.Module, int32) int32

//go:linkname Fn586 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn586
func Fn586(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn587 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn587
func Fn587(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn589 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn589
func Fn589(*base.Module, int32, int32) int32

//go:linkname Fn590 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn590
func Fn590(*base.Module, int32) int32

//go:linkname Fn591 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn591
func Fn591(*base.Module, int32, int32) int32

//go:linkname Fn592 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn592
func Fn592(*base.Module, int32, int32, int32) int32

//go:linkname Fn593 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn593
func Fn593(*base.Module, int32) int32

//go:linkname Fn595 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn595
func Fn595(*base.Module, int32, int32) int32

//go:linkname Fn596 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn596
func Fn596(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn602
func Fn602(*base.Module, int32)

//go:linkname Fn626 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn626
func Fn626(*base.Module, int32, int32) int32

//go:linkname Fn630 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn630
func Fn630(*base.Module, int32, int32, int32) int32

//go:linkname Fn631 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn631
func Fn631(*base.Module, int32, int32)

//go:linkname Fn639 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn639
func Fn639(*base.Module, int32, int32) int32

//go:linkname Fn640 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn640
func Fn640(*base.Module, int32)

//go:linkname Fn653 github.com/syumai/go-php/internal/internal/wasm2go/p2.Fn653
func Fn653(*base.Module, int32, int32) int32

//go:linkname Fn760 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn760
func Fn760(*base.Module, int32, int32, int32) int32

//go:linkname Fn762 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn762
func Fn762(*base.Module, int32, int32, int32)

//go:linkname Fn763 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn763
func Fn763(*base.Module, int32) int32

//go:linkname Fn764 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn764
func Fn764(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn771 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn771
func Fn771(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn782 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn782
func Fn782(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4454 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4454
func Fn4454(*base.Module, int32)

//go:linkname Fn4464 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4464
func Fn4464(*base.Module, int32, int32, int32)

//go:linkname Fn4466 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4466
func Fn4466(*base.Module, int32, int32, int32)

//go:linkname Fn4504 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4504
func Fn4504(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4539 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn4539
func Fn4539(*base.Module, int32, int32, int32) int32

//go:linkname Fn4573 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4573
func Fn4573(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4646 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4646
func Fn4646(*base.Module, int32)

//go:linkname Fn4671 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn4671
func Fn4671(*base.Module, int32) int32

//go:linkname Fn4694 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn4694
func Fn4694(*base.Module, int32, int32, int32) int32

//go:linkname Fn4752 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4752
func Fn4752(*base.Module, int32, int32) int32

//go:linkname Fn4754 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn4754
func Fn4754(*base.Module, int32, int32) int32

//go:linkname Fn4755 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4755
func Fn4755(*base.Module, int32, int32) int32

//go:linkname Fn4783 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn4783
func Fn4783(*base.Module, int32, int32, int32) int32

//go:linkname Fn4928 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4928
func Fn4928(*base.Module, int32) int32

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4930
func Fn4930(*base.Module, int32)

//go:linkname Fn4953 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4953
func Fn4953(*base.Module) int32

//go:linkname Fn4978 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4978
func Fn4978(*base.Module, int32) int32

//go:linkname Fn4983 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4983
func Fn4983(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6181 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn6181
func Fn6181(*base.Module, int32, int32)

//go:linkname Fn7608 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn7608
func Fn7608(*base.Module, int32, int32, int32, int32)

//go:linkname Fn7610 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn7610
func Fn7610(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10607 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn10607
func Fn10607(*base.Module, int32) int32

//go:linkname Fn10608 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn10608
func Fn10608(*base.Module, int32)
