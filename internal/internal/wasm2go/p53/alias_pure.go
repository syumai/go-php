//go:build !arm64 && !amd64

package p53

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn245 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn245
func Fn245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn248 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn248
func Fn248(*base.Module, int32) int32

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn528
func Fn528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn668 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn668
func Fn668(*base.Module, int32) int32

//go:linkname Fn672 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn672
func Fn672(*base.Module, int32, int32)

//go:linkname Fn673 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn673
func Fn673(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn679 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn679
func Fn679(*base.Module, int32, int32, int32)

//go:linkname Fn680 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn680
func Fn680(*base.Module, int32, int32, int32)

//go:linkname Fn690 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn690
func Fn690(*base.Module, int32, int32) int32

//go:linkname Fn694 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn694
func Fn694(*base.Module, int32, int32) int32

//go:linkname Fn697 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn697
func Fn697(*base.Module, int32, int32, int32) int32

//go:linkname Fn700 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn700
func Fn700(*base.Module, int32, int32) float64

//go:linkname Fn704 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn704
func Fn704(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn710 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn710
func Fn710(*base.Module, int32, int32, int32) int32

//go:linkname Fn712 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn712
func Fn712(*base.Module, int32) int32

//go:linkname Fn715 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn715
func Fn715(*base.Module, int32) int32

//go:linkname Fn722 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn722
func Fn722(*base.Module, int32, int32, int32, int32)

//go:linkname Fn724 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn724
func Fn724(*base.Module, int32, int32, int32, int32)

//go:linkname Fn726 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn726
func Fn726(*base.Module, int32, int32, int32, int32)

//go:linkname Fn727 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn727
func Fn727(*base.Module, int32, int32, int32, int32)

//go:linkname Fn822 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn822
func Fn822(*base.Module, int32)

//go:linkname Fn823 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn823
func Fn823(*base.Module, int32, int32, int32) int32

//go:linkname Fn885 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn885
func Fn885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn936 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn936
func Fn936(*base.Module, int32, int32) int32

//go:linkname Fn953 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn953
func Fn953(*base.Module, int64, int32) int32

//go:linkname Fn959 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn959
func Fn959(*base.Module, int32, int64)

//go:linkname Fn962 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn962
func Fn962(*base.Module, int64, int64, int64) int64

//go:linkname Fn963 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn963
func Fn963(*base.Module, int64, int64, int64, int32) int64

//go:linkname Fn965 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn965
func Fn965(*base.Module, int64, int64, int64) int64

//go:linkname Fn977 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn977
func Fn977(*base.Module) int32

//go:linkname Fn978 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn978
func Fn978(*base.Module, int32)

//go:linkname Fn985 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn985
func Fn985(*base.Module) int32

//go:linkname Fn986 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn986
func Fn986(*base.Module, int32)

//go:linkname Fn1064 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn1064
func Fn1064(*base.Module, int32, float64, float64, float64, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1106 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn1106
func Fn1106(*base.Module) int32

//go:linkname Fn1430 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn1430
func Fn1430(*base.Module, int32, int32, int32) int32

//go:linkname Fn2086 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn2086
func Fn2086(*base.Module, int32, int32) int32

//go:linkname Fn2123 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn2123
func Fn2123(*base.Module, int32, int32, int32) int32

//go:linkname Fn2373 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn2373
func Fn2373(*base.Module, int32, int32) int32

//go:linkname Fn2374 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn2374
func Fn2374(*base.Module, int32) int32

//go:linkname Fn2706 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn2706
func Fn2706(*base.Module, int32, int32, int32) int32

//go:linkname Fn2707 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn2707
func Fn2707(*base.Module, int32)

//go:linkname Fn3057 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn3057
func Fn3057(*base.Module, int32) int32

//go:linkname Fn3085 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn3085
func Fn3085(*base.Module)

//go:linkname Fn3088 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn3088
func Fn3088(*base.Module, int32)

//go:linkname Fn3089 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn3089
func Fn3089(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3092 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn3092
func Fn3092(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3093 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn3093
func Fn3093(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3097 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn3097
func Fn3097(*base.Module, int32, int32, int32)

//go:linkname Fn3098 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn3098
func Fn3098(*base.Module, int32)

//go:linkname Fn3155 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn3155
func Fn3155(*base.Module, int32, int32) int32

//go:linkname Fn3164 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn3164
func Fn3164(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3174 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn3174
func Fn3174(*base.Module, int32, int32, int32) int32

//go:linkname Fn3181 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn3181
func Fn3181(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3190 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn3190
func Fn3190(*base.Module, int32, int32, int32) int32

//go:linkname Fn3191 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn3191
func Fn3191(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3192 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn3192
func Fn3192(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3196 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn3196
func Fn3196(*base.Module, int32, int32)

//go:linkname Fn3224 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn3224
func Fn3224(*base.Module, int32) int32

//go:linkname Fn3236 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn3236
func Fn3236(*base.Module, int32, int32) int32

//go:linkname Fn3240 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn3240
func Fn3240(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3245 github.com/syumai/go-php/internal/internal/wasm2go/p10.Fn3245
func Fn3245(*base.Module, int32) int32

//go:linkname Fn3281 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn3281
func Fn3281(*base.Module)

//go:linkname Fn3282 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn3282
func Fn3282(*base.Module, int32)

//go:linkname Fn3284 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn3284
func Fn3284(*base.Module, int32)

//go:linkname Fn3287 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn3287
func Fn3287(*base.Module)

//go:linkname Fn3288 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn3288
func Fn3288(*base.Module, int32, int32) int32

//go:linkname Fn3290 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn3290
func Fn3290(*base.Module, int32, int32) int32

//go:linkname Fn3295 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn3295
func Fn3295(*base.Module)

//go:linkname Fn3297 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn3297
func Fn3297(*base.Module, int32, int32)

//go:linkname Fn3298 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn3298
func Fn3298(*base.Module, int32)

//go:linkname Fn3299 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn3299
func Fn3299(*base.Module, int32)

//go:linkname Fn3301 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn3301
func Fn3301(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3302 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn3302
func Fn3302(*base.Module, int32) int32

//go:linkname Fn3305 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn3305
func Fn3305(*base.Module, int32, int32)

//go:linkname Fn3308 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn3308
func Fn3308(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3314 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn3314
func Fn3314(*base.Module, int32)

//go:linkname Fn3322 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn3322
func Fn3322(*base.Module, int32)

//go:linkname Fn3495 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn3495
func Fn3495(*base.Module)

//go:linkname Fn3504 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn3504
func Fn3504(*base.Module)

//go:linkname Fn3523 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn3523
func Fn3523(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3524 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn3524
func Fn3524(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4386 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4386
func Fn4386(*base.Module, int32, int32, int32) int32

//go:linkname Fn4404 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4404
func Fn4404(*base.Module, int32)

//go:linkname Fn4413 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn4413
func Fn4413(*base.Module, int32) int32

//go:linkname Fn4418 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4418
func Fn4418(*base.Module, int32) int32

//go:linkname Fn4499 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4499
func Fn4499(*base.Module, int32, int32, int32)

//go:linkname Fn4501 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4501
func Fn4501(*base.Module, int32, int32, int32)

//go:linkname Fn4505 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4505
func Fn4505(*base.Module, int32, int32, int32)

//go:linkname Fn4509 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn4509
func Fn4509(*base.Module, int32, int32)

//go:linkname Fn4520 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4520
func Fn4520(*base.Module, int32) int32

//go:linkname Fn4521 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn4521
func Fn4521(*base.Module, int32, int32) int32

//go:linkname Fn4536 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn4536
func Fn4536(*base.Module, int32, int32, int32) int32

//go:linkname Fn4538 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4538
func Fn4538(*base.Module, int32, int32) int32

//go:linkname Fn4539 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4539
func Fn4539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4540 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn4540
func Fn4540(*base.Module) int32

//go:linkname Fn4552 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4552
func Fn4552(*base.Module, int32, int32) int32

//go:linkname Fn4553 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4553
func Fn4553(*base.Module, int32, int32) int32

//go:linkname Fn4568 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn4568
func Fn4568(*base.Module, int32) int32

//go:linkname Fn4571 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn4571
func Fn4571(*base.Module, int32, int32, int32) int32

//go:linkname Fn4572 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn4572
func Fn4572(*base.Module, int32, int32, int32) int32

//go:linkname Fn4575 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4575
func Fn4575(*base.Module, int32, int32) int32

//go:linkname Fn4578 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn4578
func Fn4578(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4586 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn4586
func Fn4586(*base.Module, int32, int32) int32

//go:linkname Fn4600 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn4600
func Fn4600(*base.Module, int32)

//go:linkname Fn4665 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4665
func Fn4665(*base.Module, int32)

//go:linkname Fn4681 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4682 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4682
func Fn4682(*base.Module, int32)

//go:linkname Fn4688 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4688
func Fn4688(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4695 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn4695
func Fn4695(*base.Module, int32, int32) int32

//go:linkname Fn4701 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn4701
func Fn4701(*base.Module, int32) int32

//go:linkname Fn4704 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4704
func Fn4704(*base.Module, int32) int32

//go:linkname Fn4707 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4707
func Fn4707(*base.Module, int32) int32

//go:linkname Fn4731 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4731
func Fn4731(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4765 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4765
func Fn4765(*base.Module, int32, int32) int32

//go:linkname Fn4776 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4776
func Fn4776(*base.Module, int32, int32, int32) int32

//go:linkname Fn4820 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4820
func Fn4820(*base.Module, int32, int32, int32)

//go:linkname Fn4830 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4830
func Fn4830(*base.Module, int32) int32

//go:linkname Fn4916 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4916
func Fn4916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4966
func Fn4966(*base.Module, int32)

//go:linkname Fn4988 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4988
func Fn4988(*base.Module) int32

//go:linkname Fn4992 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4992
func Fn4992(*base.Module) int32

//go:linkname Fn4999 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4999
func Fn4999(*base.Module) int32

//go:linkname Fn5010 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5010
func Fn5010(*base.Module, int32)

//go:linkname Fn5014 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5014
func Fn5014(*base.Module, int32) int32

//go:linkname Fn5023 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5023
func Fn5023(*base.Module, int32) int32

//go:linkname Fn5024 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5024
func Fn5024(*base.Module, int32, int32) int32

//go:linkname Fn5028 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5028
func Fn5028(*base.Module, int32, int32, int32) int32

//go:linkname Fn5045 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5045
func Fn5045(*base.Module, int32) int32

//go:linkname Fn5061 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn5061
func Fn5061(*base.Module, int32, int32) int32

//go:linkname Fn5164 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5164
func Fn5164(*base.Module, int32, int32) int32

//go:linkname Fn5438 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn5438
func Fn5438(*base.Module, int32)

//go:linkname Fn5454 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn5454
func Fn5454(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5477 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5477
func Fn5477(*base.Module, int32) int32

//go:linkname Fn5520 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5520
func Fn5520(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5537 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5537
func Fn5537(*base.Module, int32)

//go:linkname Fn5542 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5542
func Fn5542(*base.Module, int32, int32, int32) int32

//go:linkname Fn5555 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5555
func Fn5555(*base.Module, int32)

//go:linkname Fn5557 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn5557
func Fn5557(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5561 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn5561
func Fn5561(*base.Module, int32, int32)

//go:linkname Fn5562 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn5562
func Fn5562(*base.Module, int32, int32)

//go:linkname Fn5565 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn5565
func Fn5565(*base.Module, int32) int32

//go:linkname Fn5570 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn5570
func Fn5570(*base.Module, int32, int32) int32

//go:linkname Fn5572 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5572
func Fn5572(*base.Module, int32) int32

//go:linkname Fn5613 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn5613
func Fn5613(*base.Module, int32, int32) int32

//go:linkname Fn5686 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5686
func Fn5686(*base.Module, int32)

//go:linkname Fn5852 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5852
func Fn5852(*base.Module, int32)

//go:linkname Fn5853 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn5853
func Fn5853(*base.Module, int32, int32)

//go:linkname Fn6023 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6023
func Fn6023(*base.Module, int32)

//go:linkname Fn6219 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn6219
func Fn6219(*base.Module, int32, int32, int32)

//go:linkname Fn6253 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6253
func Fn6253(*base.Module, int32) int32

//go:linkname Fn6282 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6282
func Fn6282(*base.Module, int32) int32

//go:linkname Fn6310 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn6310
func Fn6310(*base.Module) int32

//go:linkname Fn6311 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6311
func Fn6311(*base.Module) int32

//go:linkname Fn6313 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn6313
func Fn6313(*base.Module) int32

//go:linkname Fn6314 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6314
func Fn6314(*base.Module, int32) int32

//go:linkname Fn6315 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6315
func Fn6315(*base.Module, int32) int32

//go:linkname Fn6329 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6329
func Fn6329(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6330 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn6330
func Fn6330(*base.Module, int32, int32) int32

//go:linkname Fn6342 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6342
func Fn6342(*base.Module, int32, int32, int32) int32

//go:linkname Fn6408 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6408
func Fn6408(*base.Module, int32, int32)

//go:linkname Fn6427 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6427
func Fn6427(*base.Module, int32) int32

//go:linkname Fn6431 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn6431
func Fn6431(*base.Module, int32)

//go:linkname Fn6432 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn6432
func Fn6432(*base.Module, int32)

//go:linkname Fn6434 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn6434
func Fn6434(*base.Module, int32) int32

//go:linkname Fn6545 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6545
func Fn6545(*base.Module, int32, int32) int32

//go:linkname Fn6558 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn6558
func Fn6558(*base.Module, int32) int32

//go:linkname Fn6560 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6560
func Fn6560(*base.Module, int32) int32

//go:linkname Fn6567 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn6567
func Fn6567(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6568 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6568
func Fn6568(*base.Module, int32) int32

//go:linkname Fn6587 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6587
func Fn6587(*base.Module, int32) int32

//go:linkname Fn6591 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn6591
func Fn6591(*base.Module, int32, int32, int32) int32

//go:linkname Fn6612 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn6612
func Fn6612(*base.Module, int32)

//go:linkname Fn6635 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn6635
func Fn6635(*base.Module, int32, int32, int32) int32

//go:linkname Fn6640 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn6640
func Fn6640(*base.Module, int32, int32, int32)

//go:linkname Fn6744 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6744
func Fn6744(*base.Module, int32) int32

//go:linkname Fn6880 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6880
func Fn6880(*base.Module, int32, int32) int32

//go:linkname Fn6883 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn6883
func Fn6883(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6888 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn6888
func Fn6888(*base.Module, int32) int32

//go:linkname Fn6892 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6892
func Fn6892(*base.Module, int32, int32) int32

//go:linkname Fn6929 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn6929
func Fn6929(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7077 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn7077
func Fn7077(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7157 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn7157
func Fn7157(*base.Module, int32, int32) int32

//go:linkname Fn7158 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn7158
func Fn7158(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7162 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn7162
func Fn7162(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7207 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn7207
func Fn7207(*base.Module, int32, int32, int32) int32

//go:linkname Fn7208 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn7208
func Fn7208(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7580 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn7580
func Fn7580(*base.Module, int32)

//go:linkname Fn8015 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn8015
func Fn8015(*base.Module, int32) int32

//go:linkname Fn8054 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn8054
func Fn8054(*base.Module, int32) int32

//go:linkname Fn8059 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8059
func Fn8059(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8130 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn8130
func Fn8130(*base.Module, int32, int32, int32) int32

//go:linkname Fn8134 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn8134
func Fn8134(*base.Module, int32, int32) int32

//go:linkname Fn8220 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn8220
func Fn8220(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8226 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn8226
func Fn8226(*base.Module, int32)

//go:linkname Fn8245 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8245
func Fn8245(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8251 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn8251
func Fn8251(*base.Module, int32, int32, int32) int32

//go:linkname Fn8254 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8254
func Fn8254(*base.Module, int32)

//go:linkname Fn8270 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn8270
func Fn8270(*base.Module, int32) int32

//go:linkname Fn8271 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn8271
func Fn8271(*base.Module, int32, int32) int32

//go:linkname Fn8272 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn8272
func Fn8272(*base.Module, int32, int32, int32) int32

//go:linkname Fn8405 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn8405
func Fn8405(*base.Module, int32)

//go:linkname Fn8406 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn8406
func Fn8406(*base.Module, int32, int32, int32) int32

//go:linkname Fn8407 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn8407
func Fn8407(*base.Module, int32)

//go:linkname Fn8425 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn8425
func Fn8425(*base.Module, int32)

//go:linkname Fn8447 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn8447
func Fn8447(*base.Module, int32, int32, int32) int32

//go:linkname Fn8498 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn8498
func Fn8498(*base.Module, int32, int32, int32) int32

//go:linkname Fn8499 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn8499
func Fn8499(*base.Module, int32, int32, int32) int32

//go:linkname Fn8522 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8522
func Fn8522(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8529 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8529
func Fn8529(*base.Module, int32)

//go:linkname Fn8536 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn8536
func Fn8536(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8537 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn8537
func Fn8537(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8549 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn8549
func Fn8549(*base.Module, int32, int32) int32

//go:linkname Fn8552 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8552
func Fn8552(*base.Module, int32, int32) int32

//go:linkname Fn8554 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn8554
func Fn8554(*base.Module, int32, int32, int32) int32

//go:linkname Fn8557 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn8557
func Fn8557(*base.Module, int32, int32, int32) int32

//go:linkname Fn8561 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn8561
func Fn8561(*base.Module, int32, int32, int32) int32

//go:linkname Fn8563 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn8563
func Fn8563(*base.Module, int32) int32

//go:linkname Fn8565 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn8565
func Fn8565(*base.Module, int32) int32

//go:linkname Fn8568 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn8568
func Fn8568(*base.Module, int32) int32

//go:linkname Fn8571 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8571
func Fn8571(*base.Module, int32) int32

//go:linkname Fn8572 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn8572
func Fn8572(*base.Module, int32) int32

//go:linkname Fn8842 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8842
func Fn8842(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8844 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8844
func Fn8844(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8872 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn8872
func Fn8872(*base.Module, int32, int32) int32

//go:linkname Fn9728 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn9728
func Fn9728(*base.Module, int32, int32) int32

//go:linkname Fn9729 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn9729
func Fn9729(*base.Module, int32, int32, int64)

//go:linkname Fn11225 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn11225
func Fn11225(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11229 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn11229
func Fn11229(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11491 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn11491
func Fn11491(*base.Module, int32)

//go:linkname Fn11494 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn11494
func Fn11494(*base.Module, int32) int32

//go:linkname Fn11719 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn11719
func Fn11719(*base.Module)

//go:linkname Fn11732 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11732
func Fn11732(*base.Module)

//go:linkname Fn11733 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11733
func Fn11733(*base.Module, int32, int32, int32)

//go:linkname Fn11734 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11734
func Fn11734(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11736 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11736
func Fn11736(*base.Module, int32, int32, int32) int32

//go:linkname Fn11737 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11737
func Fn11737(*base.Module, int32, int32, int32) int32

//go:linkname Fn11740 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn11740
func Fn11740(*base.Module, int32, int32, int32)

//go:linkname Fn11742 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn11742
func Fn11742(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12292 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn12292
func Fn12292(*base.Module, int32)

//go:linkname Fn12319 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn12319
func Fn12319(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12332 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn12332
func Fn12332(*base.Module, int32) int32

//go:linkname Fn12365 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn12365
func Fn12365(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn12753 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn12753
func Fn12753(*base.Module, int32, int32) int32

//go:linkname Fn12771 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn12771
func Fn12771(*base.Module, int32, int32) int32

//go:linkname Fn12776 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn12776
func Fn12776(*base.Module, int32, int32, int32) int32

//go:linkname Fn12779 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn12779
func Fn12779(*base.Module, int32, int32) int32

//go:linkname Fn12794 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn12794
func Fn12794(*base.Module, int32, int32, int32)

//go:linkname Fn12805 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn12805
func Fn12805(*base.Module, int32, int32, int32) int32

//go:linkname Fn13555 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn13555
func Fn13555(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13567 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn13567
func Fn13567(*base.Module, int32, int32, int32) int32

//go:linkname Fn13604 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn13604
func Fn13604(*base.Module, int32, int32)

//go:linkname Fn13606 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn13606
func Fn13606(*base.Module, int32) int32

//go:linkname Fn13607 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn13607
func Fn13607(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13660 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13660
func Fn13660(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13808 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn13808
func Fn13808(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13810 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn13810
func Fn13810(*base.Module, int32, int32) int32

//go:linkname Fn13811 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn13811
func Fn13811(*base.Module, int32)

//go:linkname Fn13812 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn13812
func Fn13812(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14469 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn14469
func Fn14469(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14546 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn14546
func Fn14546(*base.Module, int32, int32)

//go:linkname Fn14549 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn14549
func Fn14549(*base.Module, int32, int32) int32

//go:linkname Fn14550 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn14550
func Fn14550(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14551 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn14551
func Fn14551(*base.Module, int32, int32) int32

//go:linkname Fn14552 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn14552
func Fn14552(*base.Module, int32, int32)

//go:linkname Fn14554 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn14554
func Fn14554(*base.Module, int32, int32)

//go:linkname Fn14561 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn14561
func Fn14561(*base.Module, int32, int32)

//go:linkname Fn14562 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn14562
func Fn14562(*base.Module, int32, int32)

//go:linkname Fn14563 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn14563
func Fn14563(*base.Module, int32, int32)

//go:linkname Fn14600 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn14600
func Fn14600(*base.Module, int32, int32, int32)

//go:linkname Fn14607 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn14607
func Fn14607(*base.Module, int32, int32, int32) int32

//go:linkname Fn14665 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn14665
func Fn14665(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15192 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn15192
func Fn15192(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15434 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn15434
func Fn15434(*base.Module, int32, int32) int32

//go:linkname Fn15439 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn15439
func Fn15439(*base.Module, int32, int32, int32)

//go:linkname Fn16233 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16233
func Fn16233(*base.Module, int32, int32, int32)

//go:linkname Fn16235 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16235
func Fn16235(*base.Module, int32, int32)

//go:linkname Fn16238 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16238
func Fn16238(*base.Module, int32, int32)

//go:linkname Fn16248 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16248
func Fn16248(*base.Module, int32, int32, int32)

//go:linkname Fn16251 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16251
func Fn16251(*base.Module, int32, int32) int32

//go:linkname Fn16329 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16329
func Fn16329(*base.Module, int32)

//go:linkname Fn16351 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn16351
func Fn16351(*base.Module, int32)

//go:linkname Fn16362 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn16362
func Fn16362(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16391 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn16391
func Fn16391(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16394 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn16394
func Fn16394(*base.Module, int32, int32, int32) int32

//go:linkname Fn16544 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn16544
func Fn16544(*base.Module, int32, int32)

//go:linkname Fn17183 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn17183
func Fn17183(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17190 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn17190
func Fn17190(*base.Module, int32)

//go:linkname Fn17474 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn17474
func Fn17474(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn17720 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn17720
func Fn17720(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18009 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18009
func Fn18009(*base.Module, int32, int32) int32

//go:linkname Fn18010 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn18010
func Fn18010(*base.Module, int32, int32, int32) int32

//go:linkname Fn18017 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn18017
func Fn18017(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn18127 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn18127
func Fn18127(*base.Module, int32, int32) int32

//go:linkname Fn18128 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn18128
func Fn18128(*base.Module, int32, int32) int32

//go:linkname Fn18129 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn18129
func Fn18129(*base.Module, int32, int32, int32) int32

//go:linkname Fn18130 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn18130
func Fn18130(*base.Module, int32, int32)

//go:linkname Fn18131 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn18131
func Fn18131(*base.Module, int32) int32

//go:linkname Fn18325 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn18325
func Fn18325(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18397 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn18397
func Fn18397(*base.Module, int32) int32

//go:linkname Fn18401 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn18401
func Fn18401(*base.Module, int32) int64

//go:linkname Fn18469 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18469
func Fn18469(*base.Module, int32) int32

//go:linkname Fn18478 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn18478
func Fn18478(*base.Module, int32) int32

//go:linkname Fn18492 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn18492
func Fn18492(*base.Module, float64) float64

//go:linkname Fn18494 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn18494
func Fn18494(*base.Module, float64, float64) float64

//go:linkname Fn18495 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn18495
func Fn18495(*base.Module, float64, int32) int32

//go:linkname Fn18496 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn18496
func Fn18496(*base.Module, float64, float64, int32) float64

//go:linkname Fn18569 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18569
func Fn18569(*base.Module, int32, int32, int32) int32

//go:linkname Fn18571 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn18571
func Fn18571(*base.Module, int32, int32, int32) int32

//go:linkname Fn18572 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn18572
func Fn18572(*base.Module, int32, int32, int32) int32

//go:linkname Fn18573 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn18573
func Fn18573(*base.Module, int32, int32, int32) int32

//go:linkname Fn18577 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn18577
func Fn18577(*base.Module, int32, int32) int32

//go:linkname Fn18578 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn18578
func Fn18578(*base.Module, int32, int32) int32

//go:linkname Fn18585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18585
func Fn18585(*base.Module, int32) int32

//go:linkname Fn18597 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn18597
func Fn18597(*base.Module, int32) int32

//go:linkname Fn18598 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn18598
func Fn18598(*base.Module, int32)

//go:linkname Fn18779 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn18779
func Fn18779(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
