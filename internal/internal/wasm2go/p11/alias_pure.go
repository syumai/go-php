//go:build !amd64 && (!arm64 || go1.27)

package p11

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn92 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn92
func Fn92(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn266
func Fn266(*base.Module, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn268
func Fn268(*base.Module, int32, int32, int32)

//go:linkname Fn316 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn316
func Fn316(*base.Module, int32, int32, int32)

//go:linkname Fn326 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn326
func Fn326(*base.Module, int32, int32) int32

//go:linkname Fn401 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn401
func Fn401(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn403 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn403
func Fn403(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn406 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn406
func Fn406(*base.Module, int32, int32, float64, int32)

//go:linkname Fn507 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn507
func Fn507(*base.Module, int32, int32, int32) int32

//go:linkname Fn538 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn538
func Fn538(*base.Module, int32) int32

//go:linkname Fn577 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn577
func Fn577(*base.Module, int32) int32

//go:linkname Fn578 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn578
func Fn578(*base.Module, int32) int32

//go:linkname Fn579 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn580 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn580
func Fn580(*base.Module, int32) int32

//go:linkname Fn581 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn581
func Fn581(*base.Module, int32) int32

//go:linkname Fn582 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn582
func Fn582(*base.Module, int32, int32) int32

//go:linkname Fn583 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn583
func Fn583(*base.Module, int32, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn584
func Fn584(*base.Module, int32, int32, int32) int32

//go:linkname Fn585 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn585
func Fn585(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn586 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn586
func Fn586(*base.Module, int32) int32

//go:linkname Fn587 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn587
func Fn587(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn588 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn588
func Fn588(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn590 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn590
func Fn590(*base.Module, int32, int32) int32

//go:linkname Fn591 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn591
func Fn591(*base.Module, int32) int32

//go:linkname Fn592 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn592
func Fn592(*base.Module, int32, int32) int32

//go:linkname Fn593 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn593
func Fn593(*base.Module, int32, int32, int32) int32

//go:linkname Fn594 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn594
func Fn594(*base.Module, int32) int32

//go:linkname Fn596 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn596
func Fn596(*base.Module, int32, int32) int32

//go:linkname Fn597 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn597
func Fn597(*base.Module, int32, int32) int32

//go:linkname Fn603 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn603
func Fn603(*base.Module, int32)

//go:linkname Fn627 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn627
func Fn627(*base.Module, int32, int32) int32

//go:linkname Fn631 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn631
func Fn631(*base.Module, int32, int32, int32) int32

//go:linkname Fn632 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn632
func Fn632(*base.Module, int32, int32)

//go:linkname Fn640 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn640
func Fn640(*base.Module, int32, int32) int32

//go:linkname Fn641 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn641
func Fn641(*base.Module, int32)

//go:linkname Fn654 github.com/syumai/go-php/internal/internal/wasm2go/p2.Fn654
func Fn654(*base.Module, int32, int32) int32

//go:linkname Fn763 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn763
func Fn763(*base.Module, int32, int32, int32) int32

//go:linkname Fn765 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn765
func Fn765(*base.Module, int32, int32, int32)

//go:linkname Fn766 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn766
func Fn766(*base.Module, int32) int32

//go:linkname Fn774 github.com/syumai/go-php/internal/internal/wasm2go/p42.Fn774
func Fn774(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn787 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn787
func Fn787(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1378 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn1378
func Fn1378(*base.Module, int32, int32) int32

//go:linkname Fn1932 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn1932
func Fn1932(*base.Module, int32, int32, int32) int32

//go:linkname Fn2088 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn2088
func Fn2088(*base.Module, int32, int32) int32

//go:linkname Fn3184 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn3184
func Fn3184(*base.Module, int32, int32) int32

//go:linkname Fn4489 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4489
func Fn4489(*base.Module, int32)

//go:linkname Fn4499 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4499
func Fn4499(*base.Module, int32, int32, int32)

//go:linkname Fn4501 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4501
func Fn4501(*base.Module, int32, int32, int32)

//go:linkname Fn4520 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4520
func Fn4520(*base.Module, int32) int32

//go:linkname Fn4536 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn4536
func Fn4536(*base.Module, int32, int32, int32) int32

//go:linkname Fn4537 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn4537
func Fn4537(*base.Module, int32, int32) int32

//go:linkname Fn4539 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4539
func Fn4539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4681 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4686 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4686
func Fn4686(*base.Module, int32)

//go:linkname Fn4707 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4707
func Fn4707(*base.Module, int32) int32

//go:linkname Fn4730 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn4730
func Fn4730(*base.Module, int32, int32, int32) int32

//go:linkname Fn4731 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4731
func Fn4731(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4788 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4788
func Fn4788(*base.Module, int32, int32) int32

//go:linkname Fn4790 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4790
func Fn4790(*base.Module, int32, int32) int32

//go:linkname Fn4791 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn4791
func Fn4791(*base.Module, int32, int32) int32

//go:linkname Fn4819 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn4819
func Fn4819(*base.Module, int32, int32, int32) int32

//go:linkname Fn4902 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4902
func Fn4902(*base.Module, int32, int32) int32

//go:linkname Fn4964 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4964
func Fn4964(*base.Module, int32) int32

//go:linkname Fn4966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4966
func Fn4966(*base.Module, int32)

//go:linkname Fn4989 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4989
func Fn4989(*base.Module) int32

//go:linkname Fn5014 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5014
func Fn5014(*base.Module, int32) int32

//go:linkname Fn5019 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5019
func Fn5019(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5057 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn5057
func Fn5057(*base.Module, int32, int32) int32

//go:linkname Fn5058 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5058
func Fn5058(*base.Module, int32) int32

//go:linkname Fn5075 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5075
func Fn5075(*base.Module, int32, int32) int32

//go:linkname Fn5148 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5148
func Fn5148(*base.Module, int32, int32) int32

//go:linkname Fn5188 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5188
func Fn5188(*base.Module, int32)

//go:linkname Fn5199 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5199
func Fn5199(*base.Module, int32) int32

//go:linkname Fn5212 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5212
func Fn5212(*base.Module, int32) int32

//go:linkname Fn5382 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5382
func Fn5382(*base.Module, int32, int32) int32

//go:linkname Fn5391 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn5391
func Fn5391(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5419 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5419
func Fn5419(*base.Module, int32, int32) int32

//go:linkname Fn5501 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5501
func Fn5501(*base.Module, int32, int32) int32

//go:linkname Fn5520 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5520
func Fn5520(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6014 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6014
func Fn6014(*base.Module) int32

//go:linkname Fn6023 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6023
func Fn6023(*base.Module, int32)

//go:linkname Fn6025 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6025
func Fn6025(*base.Module, int32) int32

//go:linkname Fn6026 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn6026
func Fn6026(*base.Module, int32) int32

//go:linkname Fn6033 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6033
func Fn6033(*base.Module, int32, int32) int32

//go:linkname Fn6035 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6035
func Fn6035(*base.Module, int32) int32

//go:linkname Fn6103 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn6103
func Fn6103(*base.Module, int32, int32, int32) int32

//go:linkname Fn6104 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn6104
func Fn6104(*base.Module, int32, int32) int32

//go:linkname Fn18554 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18554
func Fn18554(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18556 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn18556
func Fn18556(*base.Module, int32, int32, int32) int32

//go:linkname Fn18572 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn18572
func Fn18572(*base.Module, int32, int32, int32) int32

//go:linkname Fn18578 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn18578
func Fn18578(*base.Module, int32, int32) int32

//go:linkname Fn18585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18585
func Fn18585(*base.Module, int32) int32

//go:linkname Fn18597 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn18597
func Fn18597(*base.Module, int32) int32

//go:linkname Fn18598 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn18598
func Fn18598(*base.Module, int32)

//go:linkname Fn18814 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn18814
func Fn18814(*base.Module, int32, int32, int32) int32
