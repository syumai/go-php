//go:build !amd64 && (!arm64 || go1.27)

package p4

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn266
func Fn266(*base.Module, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn268
func Fn268(*base.Module, int32, int32, int32)

//go:linkname Fn401 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn401
func Fn401(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn507 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn507
func Fn507(*base.Module, int32, int32, int32) int32

//go:linkname Fn538 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn538
func Fn538(*base.Module, int32) int32

//go:linkname Fn577 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn577
func Fn577(*base.Module, int32) int32

//go:linkname Fn578 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn578
func Fn578(*base.Module, int32) int32

//go:linkname Fn579 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn580 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn580
func Fn580(*base.Module, int32) int32

//go:linkname Fn581 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn581
func Fn581(*base.Module, int32) int32

//go:linkname Fn582 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn582
func Fn582(*base.Module, int32, int32) int32

//go:linkname Fn583 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn583
func Fn583(*base.Module, int32, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn584
func Fn584(*base.Module, int32, int32, int32) int32

//go:linkname Fn585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn585
func Fn585(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn586 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn586
func Fn586(*base.Module, int32) int32

//go:linkname Fn587 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn587
func Fn587(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn588 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn588
func Fn588(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn590 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn590
func Fn590(*base.Module, int32, int32) int32

//go:linkname Fn591 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn591
func Fn591(*base.Module, int32) int32

//go:linkname Fn592 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn592
func Fn592(*base.Module, int32, int32) int32

//go:linkname Fn593 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn593
func Fn593(*base.Module, int32, int32, int32) int32

//go:linkname Fn594 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn594
func Fn594(*base.Module, int32) int32

//go:linkname Fn596 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn596
func Fn596(*base.Module, int32, int32) int32

//go:linkname Fn597 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn597
func Fn597(*base.Module, int32, int32) int32

//go:linkname Fn603 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn603
func Fn603(*base.Module, int32)

//go:linkname Fn627 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn627
func Fn627(*base.Module, int32, int32) int32

//go:linkname Fn631 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn631
func Fn631(*base.Module, int32, int32, int32) int32

//go:linkname Fn632 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn632
func Fn632(*base.Module, int32, int32)

//go:linkname Fn640 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn640
func Fn640(*base.Module, int32, int32) int32

//go:linkname Fn641 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn641
func Fn641(*base.Module, int32)

//go:linkname Fn654 github.com/syumai/go-php/internal/internal/wasm2go/p2.Fn654
func Fn654(*base.Module, int32, int32) int32

//go:linkname Fn672 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn672
func Fn672(*base.Module, int32, int32)

//go:linkname Fn673 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn673
func Fn673(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn763 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn763
func Fn763(*base.Module, int32, int32, int32) int32

//go:linkname Fn765 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn765
func Fn765(*base.Module, int32, int32, int32)

//go:linkname Fn766 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn766
func Fn766(*base.Module, int32) int32

//go:linkname Fn767 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn767
func Fn767(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn774 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn774
func Fn774(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn787 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn787
func Fn787(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2716 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn2716
func Fn2716(*base.Module, int32)

//go:linkname Fn4459 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4459
func Fn4459(*base.Module, int32)

//go:linkname Fn4469 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4469
func Fn4469(*base.Module, int32, int32, int32)

//go:linkname Fn4471 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4471
func Fn4471(*base.Module, int32, int32, int32)

//go:linkname Fn4509 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4509
func Fn4509(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4544 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4544
func Fn4544(*base.Module, int32, int32, int32) int32

//go:linkname Fn4578 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn4578
func Fn4578(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4651 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4651
func Fn4651(*base.Module, int32)

//go:linkname Fn4677 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4677
func Fn4677(*base.Module, int32) int32

//go:linkname Fn4700 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4700
func Fn4700(*base.Module, int32, int32, int32) int32

//go:linkname Fn4758 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4758
func Fn4758(*base.Module, int32, int32) int32

//go:linkname Fn4760 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4760
func Fn4760(*base.Module, int32, int32) int32

//go:linkname Fn4761 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4761
func Fn4761(*base.Module, int32, int32) int32

//go:linkname Fn4789 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn4789
func Fn4789(*base.Module, int32, int32, int32) int32

//go:linkname Fn4934 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4934
func Fn4934(*base.Module, int32) int32

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4936
func Fn4936(*base.Module, int32)

//go:linkname Fn4959 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4959
func Fn4959(*base.Module) int32

//go:linkname Fn4984 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4989 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4989
func Fn4989(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6187 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6187
func Fn6187(*base.Module, int32, int32)

//go:linkname Fn13468 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn13468
func Fn13468(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13470 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13470
func Fn13470(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17681 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn17681
func Fn17681(*base.Module, int32) int32

//go:linkname Fn17682 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn17682
func Fn17682(*base.Module, int32)
