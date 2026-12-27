//go:build !arm64 && !amd64

package p86

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn80 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn80
func Fn80(*base.Module, int32)

//go:linkname Fn82 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn82
func Fn82(*base.Module, int32, int32) int32

//go:linkname Fn86 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn86
func Fn86(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn95 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn95
func Fn95(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn177 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn177
func Fn177(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn320 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn320
func Fn320(*base.Module, int32, int32, int32) int32

//go:linkname Fn324 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn324
func Fn324(*base.Module, int32, int32, int32) int32

//go:linkname Fn329 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn329
func Fn329(*base.Module, int32, int32) int32

//go:linkname Fn414 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn414
func Fn414(*base.Module, int32, int32, int32) int32

//go:linkname Fn507 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn507
func Fn507(*base.Module, int32, int32, int32) int32

//go:linkname Fn510 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn510
func Fn510(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn528
func Fn528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn579 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn580 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn580
func Fn580(*base.Module, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn584
func Fn584(*base.Module, int32, int32, int32) int32

//go:linkname Fn591 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn591
func Fn591(*base.Module, int32) int32

//go:linkname Fn596 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn596
func Fn596(*base.Module, int32, int32) int32

//go:linkname Fn668 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn668
func Fn668(*base.Module, int32) int32

//go:linkname Fn671 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn671
func Fn671(*base.Module)

//go:linkname Fn672 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn672
func Fn672(*base.Module, int32, int32)

//go:linkname Fn673 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn673
func Fn673(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn678 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn678
func Fn678(*base.Module, int32, int32, int32)

//go:linkname Fn679 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn679
func Fn679(*base.Module, int32, int32, int32)

//go:linkname Fn680 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn680
func Fn680(*base.Module, int32, int32, int32)

//go:linkname Fn683 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn683
func Fn683(*base.Module, int32, int32, int32, int32)

//go:linkname Fn690 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn690
func Fn690(*base.Module, int32, int32) int32

//go:linkname Fn697 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn697
func Fn697(*base.Module, int32, int32, int32) int32

//go:linkname Fn700 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn700
func Fn700(*base.Module, int32, int32) float64

//go:linkname Fn703 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn703
func Fn703(*base.Module, int32, int32) int32

//go:linkname Fn708 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn708
func Fn708(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn709 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn709
func Fn709(*base.Module, int32)

//go:linkname Fn710 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn710
func Fn710(*base.Module, int32, int32, int32) int32

//go:linkname Fn711 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn711
func Fn711(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn712 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn712
func Fn712(*base.Module, int32) int32

//go:linkname Fn714 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn714
func Fn714(*base.Module, int32, int32, int32) int32

//go:linkname Fn719 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn719
func Fn719(*base.Module, int32, int32) int32

//go:linkname Fn724 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn724
func Fn724(*base.Module, int32, int32, int32, int32)

//go:linkname Fn726 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn726
func Fn726(*base.Module, int32, int32, int32, int32)

//go:linkname Fn727 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn727
func Fn727(*base.Module, int32, int32, int32, int32)

//go:linkname Fn788 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn788
func Fn788(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn791 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn791
func Fn791(*base.Module, int32, int32, int32, int32)

//go:linkname Fn795 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn795
func Fn795(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn878 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn878
func Fn878(*base.Module, int32, int32)

//go:linkname Fn885 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn885
func Fn885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn945 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn945
func Fn945(*base.Module, int32, int64, int32) int32

//go:linkname Fn959 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn959
func Fn959(*base.Module, int32, int64)

//go:linkname Fn960 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn960
func Fn960(*base.Module, int32, int64)

//go:linkname Fn961 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn961
func Fn961(*base.Module, int32, int32)

//go:linkname Fn980 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn980
func Fn980(*base.Module, int32) int32

//go:linkname Fn985 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn985
func Fn985(*base.Module) int32

//go:linkname Fn1071 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn1071
func Fn1071(*base.Module, int32) int32

//go:linkname Fn1138 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn1138
func Fn1138(*base.Module, int32)

//go:linkname Fn1198 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn1198
func Fn1198(*base.Module, int32, int32, int32) int32

//go:linkname Fn1245 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn1245
func Fn1245(*base.Module, int32, int32, int32)

//go:linkname Fn1246 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn1246
func Fn1246(*base.Module, int32, int32)

//go:linkname Fn1398 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn1398
func Fn1398(*base.Module)

//go:linkname Fn1399 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn1399
func Fn1399(*base.Module, int32, int32)

//go:linkname Fn1400 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn1400
func Fn1400(*base.Module)

//go:linkname Fn1401 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn1401
func Fn1401(*base.Module, int32, int32)

//go:linkname Fn1402 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn1402
func Fn1402(*base.Module, int32) int32

//go:linkname Fn1454 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn1454
func Fn1454(*base.Module, int32)

//go:linkname Fn1518 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn1518
func Fn1518(*base.Module, int32, int32, int32) int32

//go:linkname Fn1519 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn1519
func Fn1519(*base.Module, int32, int32, int32) int32

//go:linkname Fn1533 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn1533
func Fn1533(*base.Module, int32, int32, int32)

//go:linkname Fn1536 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn1536
func Fn1536(*base.Module, int32, int32)

//go:linkname Fn1561 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn1561
func Fn1561(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1595 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn1595
func Fn1595(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1635 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1635
func Fn1635(*base.Module, int32, int32, int32)

//go:linkname Fn1883 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn1883
func Fn1883(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2001 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn2001
func Fn2001(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2134 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn2134
func Fn2134(*base.Module, int32)

//go:linkname Fn2137 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn2137
func Fn2137(*base.Module, int32) int32

//go:linkname Fn2254 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn2254
func Fn2254(*base.Module, int32, int32, int32) int32

//go:linkname Fn2255 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn2255
func Fn2255(*base.Module, int32)

//go:linkname Fn2361 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn2361
func Fn2361(*base.Module, int32)

//go:linkname Fn2584 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn2584
func Fn2584(*base.Module, int32, int32, int32) int32

//go:linkname Fn3027 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn3027
func Fn3027(*base.Module, int32) int32

//go:linkname Fn3058 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn3058
func Fn3058(*base.Module, int32)

//go:linkname Fn3059 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn3059
func Fn3059(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3062 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn3062
func Fn3062(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3063 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn3063
func Fn3063(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3067 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn3067
func Fn3067(*base.Module, int32, int32, int32)

//go:linkname Fn3068 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn3068
func Fn3068(*base.Module, int32)

//go:linkname Fn3134 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn3134
func Fn3134(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3135 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn3135
func Fn3135(*base.Module, int32, int32, int32) int32

//go:linkname Fn3144 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn3144
func Fn3144(*base.Module, int32, int32, int32) int32

//go:linkname Fn3148 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn3148
func Fn3148(*base.Module, int32, int32) int32

//go:linkname Fn3160 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn3160
func Fn3160(*base.Module, int32, int32, int32) int32

//go:linkname Fn3165 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn3165
func Fn3165(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3206 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn3206
func Fn3206(*base.Module, int32, int32) int32

//go:linkname Fn3208 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn3208
func Fn3208(*base.Module, int32, int32) int32

//go:linkname Fn3211 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn3211
func Fn3211(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3215 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn3215
func Fn3215(*base.Module, int32) int32

//go:linkname Fn3224 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn3224
func Fn3224(*base.Module, int32, int32, int32) int32

//go:linkname Fn3230 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn3230
func Fn3230(*base.Module, int32) int32

//go:linkname Fn3258 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn3258
func Fn3258(*base.Module, int32, int32) int32

//go:linkname Fn3260 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn3260
func Fn3260(*base.Module, int32, int32) int32

//go:linkname Fn3269 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn3269
func Fn3269(*base.Module, int32)

//go:linkname Fn3271 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn3271
func Fn3271(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3275 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn3275
func Fn3275(*base.Module, int32, int32)

//go:linkname Fn3287 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn3287
func Fn3287(*base.Module, int32)

//go:linkname Fn3609 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn3609
func Fn3609(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4044 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn4044
func Fn4044(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4357 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4357
func Fn4357(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4373 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4373
func Fn4373(*base.Module, int32)

//go:linkname Fn4374 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4374
func Fn4374(*base.Module, int32)

//go:linkname Fn4390 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4390
func Fn4390(*base.Module, int32) int32

//go:linkname Fn4418 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4418
func Fn4418(*base.Module, int32)

//go:linkname Fn4441 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4441
func Fn4441(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4450 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4450
func Fn4450(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4469 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4469
func Fn4469(*base.Module, int32, int32, int32)

//go:linkname Fn4471 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4471
func Fn4471(*base.Module, int32, int32, int32)

//go:linkname Fn4475 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4475
func Fn4475(*base.Module, int32, int32, int32)

//go:linkname Fn4477 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4477
func Fn4477(*base.Module, int32, int32)

//go:linkname Fn4490 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4490
func Fn4490(*base.Module, int32) int32

//go:linkname Fn4504 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4504
func Fn4504(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4506 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn4506
func Fn4506(*base.Module, int32, int32, int32) int32

//go:linkname Fn4509 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4509
func Fn4509(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4510 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4510
func Fn4510(*base.Module) int32

//go:linkname Fn4511 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4511
func Fn4511(*base.Module) int32

//go:linkname Fn4538 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4538
func Fn4538(*base.Module, int32) int32

//go:linkname Fn4542 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4542
func Fn4542(*base.Module, int32, int32, int32) int32

//go:linkname Fn4549 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn4549
func Fn4549(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4553 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4553
func Fn4553(*base.Module, int32, int32, int32) int32

//go:linkname Fn4555 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn4555
func Fn4555(*base.Module, int32, int32, int32) int32

//go:linkname Fn4558 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4558
func Fn4558(*base.Module, int32, int32, int32) int32

//go:linkname Fn4571 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4571
func Fn4571(*base.Module, int32)

//go:linkname Fn4574 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn4574
func Fn4574(*base.Module, int32, int32, int32)

//go:linkname Fn4577 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4577
func Fn4577(*base.Module, int32) int32

//go:linkname Fn4580 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4580
func Fn4580(*base.Module, int32, int32) int32

//go:linkname Fn4600 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4600
func Fn4600(*base.Module, int32, int32)

//go:linkname Fn4635 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4635
func Fn4635(*base.Module, int32)

//go:linkname Fn4648 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4648
func Fn4648(*base.Module, int32)

//go:linkname Fn4651 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4651
func Fn4651(*base.Module, int32)

//go:linkname Fn4652 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4652
func Fn4652(*base.Module, int32)

//go:linkname Fn4656 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4656
func Fn4656(*base.Module, int32)

//go:linkname Fn4658 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn4658
func Fn4658(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4671 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4671
func Fn4671(*base.Module, int32) int32

//go:linkname Fn4672 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4672
func Fn4672(*base.Module, float64) int32

//go:linkname Fn4674 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4674
func Fn4674(*base.Module, int32) int32

//go:linkname Fn4677 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4677
func Fn4677(*base.Module, int32) int32

//go:linkname Fn4691 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4691
func Fn4691(*base.Module, int32) int32

//go:linkname Fn4701 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4701
func Fn4701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4725 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn4725
func Fn4725(*base.Module, int32)

//go:linkname Fn4727 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn4727
func Fn4727(*base.Module, int32)

//go:linkname Fn4757 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn4757
func Fn4757(*base.Module, int32) int32

//go:linkname Fn4770 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4770
func Fn4770(*base.Module, int32, int32, int32) int32

//go:linkname Fn4775 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4775
func Fn4775(*base.Module, int32) int32

//go:linkname Fn4806 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4806
func Fn4806(*base.Module, int32, int32, int32) int32

//go:linkname Fn4808 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4808
func Fn4808(*base.Module, int32, int32, int32)

//go:linkname Fn4809 github.com/syumai/go-php/internal/internal/wasm2go/p13.Fn4809
func Fn4809(*base.Module, int32)

//go:linkname Fn4825 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4825
func Fn4825(*base.Module, int32) int32

//go:linkname Fn4931 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4931
func Fn4931(*base.Module, int32, int32, int32)

//go:linkname Fn4933 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4933
func Fn4933(*base.Module, int32)

//go:linkname Fn4934 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4934
func Fn4934(*base.Module, int32) int32

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4936
func Fn4936(*base.Module, int32)

//go:linkname Fn4938 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4938
func Fn4938(*base.Module, int32, int32, int32)

//go:linkname Fn4958 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4958
func Fn4958(*base.Module) int32

//go:linkname Fn4960 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4960
func Fn4960(*base.Module) int32

//go:linkname Fn4961 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4961
func Fn4961(*base.Module) int32

//go:linkname Fn4969 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4969
func Fn4969(*base.Module) int32

//go:linkname Fn4984 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4984
func Fn4984(*base.Module, int32) int32

//go:linkname Fn4985 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn4985
func Fn4985(*base.Module, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn4986
func Fn4986(*base.Module, int32, int32, int32) int32

//go:linkname Fn4987 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4987
func Fn4987(*base.Module, int32, int32, int32) int32

//go:linkname Fn4989 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4989
func Fn4989(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4990 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4990
func Fn4990(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4991 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4991
func Fn4991(*base.Module, int32, int32) int32

//go:linkname Fn4992 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4992
func Fn4992(*base.Module, int32, int32) int32

//go:linkname Fn4993 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4993
func Fn4993(*base.Module, int32) int32

//go:linkname Fn4994 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4994
func Fn4994(*base.Module, int32, int32) int32

//go:linkname Fn4996 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4996
func Fn4996(*base.Module, int32) int32

//go:linkname Fn5000 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5000
func Fn5000(*base.Module, int32, int32, int32) int32

//go:linkname Fn5028 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5028
func Fn5028(*base.Module, int32) int32

//go:linkname Fn5031 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5031
func Fn5031(*base.Module, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5104 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn5104
func Fn5104(*base.Module, int32) int32

//go:linkname Fn5113 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5113
func Fn5113(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5247 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5247
func Fn5247(*base.Module, int32) int32

//go:linkname Fn5251 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5251
func Fn5251(*base.Module, int32)

//go:linkname Fn5266 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn5266
func Fn5266(*base.Module, int32, int32, int32) int32

//go:linkname Fn5271 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn5271
func Fn5271(*base.Module, int32)

//go:linkname Fn5297 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5297
func Fn5297(*base.Module, int32, int32) int32

//go:linkname Fn5403 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn5403
func Fn5403(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5407 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn5407
func Fn5407(*base.Module, int32) int32

//go:linkname Fn5457 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5457
func Fn5457(*base.Module, int32) int32

//go:linkname Fn5490 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn5490
func Fn5490(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5492 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5492
func Fn5492(*base.Module, int32)

//go:linkname Fn5493 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn5493
func Fn5493(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5500 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5500
func Fn5500(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5507 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5507
func Fn5507(*base.Module, int32)

//go:linkname Fn5519 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5519
func Fn5519(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5525 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5525
func Fn5525(*base.Module, int32)

//go:linkname Fn5540 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn5540
func Fn5540(*base.Module, int32, int32) int32

//go:linkname Fn5717 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5717
func Fn5717(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5725 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn5725
func Fn5725(*base.Module, int32, int32) int32

//go:linkname Fn5829 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn5829
func Fn5829(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5838 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn5838
func Fn5838(*base.Module, int32, int32, int32)

//go:linkname Fn5854 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5854
func Fn5854(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6073 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn6073
func Fn6073(*base.Module, int32, int32, int32) int32

//go:linkname Fn6194 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6194
func Fn6194(*base.Module, int32, int32) int32

//go:linkname Fn6208 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn6208
func Fn6208(*base.Module, int32, int32) int32

//go:linkname Fn6221 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6221
func Fn6221(*base.Module, int32) int32

//go:linkname Fn6223 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6223
func Fn6223(*base.Module, int32) int32

//go:linkname Fn6225 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn6225
func Fn6225(*base.Module, int32, int32, int32) int32

//go:linkname Fn6228 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6228
func Fn6228(*base.Module, int32, int32) int32

//go:linkname Fn6231 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn6231
func Fn6231(*base.Module, int32, int32) int32

//go:linkname Fn6234 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn6234
func Fn6234(*base.Module, int32, int32)

//go:linkname Fn6238 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6238
func Fn6238(*base.Module, int32)

//go:linkname Fn6252 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6252
func Fn6252(*base.Module, int32) int32

//go:linkname Fn6265 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6265
func Fn6265(*base.Module, int32) int32

//go:linkname Fn6268 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6268
func Fn6268(*base.Module, int32, int32) int32

//go:linkname Fn6276 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6276
func Fn6276(*base.Module, int32, int32) int32

//go:linkname Fn6296 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6296
func Fn6296(*base.Module, int32, int32, int32) int32

//go:linkname Fn6300 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn6300
func Fn6300(*base.Module, int32, int32) int32

//go:linkname Fn6312 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6312
func Fn6312(*base.Module, int32, int32, int32) int32

//go:linkname Fn6378 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6378
func Fn6378(*base.Module, int32, int32)

//go:linkname Fn6387 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6387
func Fn6387(*base.Module) int32

//go:linkname Fn6388 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6388
func Fn6388(*base.Module, int32)

//go:linkname Fn6390 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6390
func Fn6390(*base.Module, int32) int32

//go:linkname Fn6396 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6396
func Fn6396(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6397 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6397
func Fn6397(*base.Module, int32) int32

//go:linkname Fn6398 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6398
func Fn6398(*base.Module) int32

//go:linkname Fn6401 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn6401
func Fn6401(*base.Module, int32)

//go:linkname Fn6402 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6402
func Fn6402(*base.Module, int32)

//go:linkname Fn6404 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn6404
func Fn6404(*base.Module, int32) int32

//go:linkname Fn6465 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn6465
func Fn6465(*base.Module, int32) int32

//go:linkname Fn6466 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn6466
func Fn6466(*base.Module, int32)

//go:linkname Fn6470 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn6470
func Fn6470(*base.Module, int32) int32

//go:linkname Fn6513 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn6513
func Fn6513(*base.Module, int32, int32, int32) int32

//go:linkname Fn6515 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6515
func Fn6515(*base.Module, int32, int32) int32

//go:linkname Fn6516 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6516
func Fn6516(*base.Module, int32, int32, int32) int32

//go:linkname Fn6518 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn6518
func Fn6518(*base.Module, int32)

//go:linkname Fn6528 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn6528
func Fn6528(*base.Module, int32) int32

//go:linkname Fn6533 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6533
func Fn6533(*base.Module, int32) int32

//go:linkname Fn6534 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6534
func Fn6534(*base.Module, int32) int32

//go:linkname Fn6538 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn6538
func Fn6538(*base.Module, int32) int32

//go:linkname Fn6540 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6540
func Fn6540(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6556 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn6556
func Fn6556(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6557 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6557
func Fn6557(*base.Module, int32) int32

//go:linkname Fn6616 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn6616
func Fn6616(*base.Module, int32, int32) int32

//go:linkname Fn6636 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn6636
func Fn6636(*base.Module, int32, int32) int32

//go:linkname Fn6657 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6657
func Fn6657(*base.Module, int32, int32, int32) int32

//go:linkname Fn6660 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6660
func Fn6660(*base.Module, int32) int32

//go:linkname Fn6667 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6667
func Fn6667(*base.Module, int32) int32

//go:linkname Fn6668 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn6668
func Fn6668(*base.Module, int32, int64, int32) int32

//go:linkname Fn6674 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn6674
func Fn6674(*base.Module, int32, int32) int32

//go:linkname Fn6676 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn6676
func Fn6676(*base.Module, int32, int32) int32

//go:linkname Fn6682 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn6682
func Fn6682(*base.Module, int32, int32) int32

//go:linkname Fn6694 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6694
func Fn6694(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6695 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6695
func Fn6695(*base.Module, int32, int32) int32

//go:linkname Fn6697 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6697
func Fn6697(*base.Module, int32, int32, int32) int32

//go:linkname Fn6702 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn6702
func Fn6702(*base.Module, int32, int32) int32

//go:linkname Fn6703 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn6703
func Fn6703(*base.Module, int32, int32, int32) int32

//go:linkname Fn6711 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6711
func Fn6711(*base.Module, int32, int32, int32) int32

//go:linkname Fn6728 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6728
func Fn6728(*base.Module, int32)

//go:linkname Fn6786 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6786
func Fn6786(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6787 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn6787
func Fn6787(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6824 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6824
func Fn6824(*base.Module, int32)

//go:linkname Fn6855 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6855
func Fn6855(*base.Module, int32)

//go:linkname Fn6858 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6858
func Fn6858(*base.Module, int32) int32

//go:linkname Fn6859 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn6859
func Fn6859(*base.Module, int32, int32) int32

//go:linkname Fn6876 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn6876
func Fn6876(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6889 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6889
func Fn6889(*base.Module, int32, int32, int32) int32

//go:linkname Fn6971 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn6971
func Fn6971(*base.Module, int32, int32) int32

//go:linkname Fn6973 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn6973
func Fn6973(*base.Module, int32, int32) int32

//go:linkname Fn6976 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn6976
func Fn6976(*base.Module, int32, int32) int32

//go:linkname Fn6978 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6978
func Fn6978(*base.Module, int32) int32

//go:linkname Fn7024 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn7024
func Fn7024(*base.Module) int32

//go:linkname Fn7025 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn7025
func Fn7025(*base.Module, int32)

//go:linkname Fn7034 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn7034
func Fn7034(*base.Module, int32) int32

//go:linkname Fn7035 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn7035
func Fn7035(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7036 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn7036
func Fn7036(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7038 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn7038
func Fn7038(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7058 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn7058
func Fn7058(*base.Module, int32)

//go:linkname Fn7061 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn7061
func Fn7061(*base.Module, int32, int64, int32) int32

//go:linkname Fn7062 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn7062
func Fn7062(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7145 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn7145
func Fn7145(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7166 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn7166
func Fn7166(*base.Module, int32, int32, int32) int32

//go:linkname Fn7205 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn7205
func Fn7205(*base.Module, int32) int32

//go:linkname Fn7235 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn7235
func Fn7235(*base.Module, int32, int32, int32) int32

//go:linkname Fn7236 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn7236
func Fn7236(*base.Module, int32, int32, int32) int32

//go:linkname Fn7262 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn7262
func Fn7262(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7279 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn7279
func Fn7279(*base.Module, int32, int32)

//go:linkname Fn7284 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn7284
func Fn7284(*base.Module, int32, int32, int32)

//go:linkname Fn7286 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn7286
func Fn7286(*base.Module, int32, int32)

//go:linkname Fn7378 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn7378
func Fn7378(*base.Module, int32) int32

//go:linkname Fn7382 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn7382
func Fn7382(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7449 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn7449
func Fn7449(*base.Module, int32, int32, int32) int32

//go:linkname Fn7450 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn7450
func Fn7450(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7533 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn7533
func Fn7533(*base.Module, int32, int32, int32) int32

//go:linkname Fn7555 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn7555
func Fn7555(*base.Module, int32) int32

//go:linkname Fn7556 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn7556
func Fn7556(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7649 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn7649
func Fn7649(*base.Module, int32)

//go:linkname Fn7652 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn7652
func Fn7652(*base.Module, int32, int32, int32) int32

//go:linkname Fn7742 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn7742
func Fn7742(*base.Module, int32, int32) int32

//go:linkname Fn7743 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn7743
func Fn7743(*base.Module, int32, int32)

//go:linkname Fn7855 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn7855
func Fn7855(*base.Module, int32)

//go:linkname Fn7994 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn7994
func Fn7994(*base.Module, int32)

//go:linkname Fn8037 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn8037
func Fn8037(*base.Module, int32, int32) int32

//go:linkname Fn8091 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn8091
func Fn8091(*base.Module, int32, int32) int32

//go:linkname Fn8092 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn8092
func Fn8092(*base.Module, int32, int32) int32

//go:linkname Fn8093 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn8093
func Fn8093(*base.Module, int32) int32

//go:linkname Fn8094 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn8094
func Fn8094(*base.Module, int32, int32) int32

//go:linkname Fn8122 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn8122
func Fn8122(*base.Module, int32, int32, int32) int32

//go:linkname Fn8123 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn8123
func Fn8123(*base.Module, int32, int32) int32

//go:linkname Fn8196 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn8196
func Fn8196(*base.Module, int32)

//go:linkname Fn8197 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn8197
func Fn8197(*base.Module, int32, int32) int32

//go:linkname Fn8240 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn8240
func Fn8240(*base.Module, int32) int32

//go:linkname Fn8241 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn8241
func Fn8241(*base.Module, int32, int32) int32

//go:linkname Fn8242 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32

//go:linkname Fn8321 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn8321
func Fn8321(*base.Module, int32) int32

//go:linkname Fn8373 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8373
func Fn8373(*base.Module, int32, int32, int32) int32

//go:linkname Fn8375 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn8375
func Fn8375(*base.Module, int32)

//go:linkname Fn8376 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8376
func Fn8376(*base.Module, int32, int32, int32) int32

//go:linkname Fn8379 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8379
func Fn8379(*base.Module, int32, int32) int32

//go:linkname Fn8382 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn8382
func Fn8382(*base.Module, int32, int32) int32

//go:linkname Fn8385 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn8385
func Fn8385(*base.Module, int32, int32) int32

//go:linkname Fn8391 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn8391
func Fn8391(*base.Module, int32, int32) int32

//go:linkname Fn8395 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn8395
func Fn8395(*base.Module, int32)

//go:linkname Fn8396 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8396
func Fn8396(*base.Module, int32)

//go:linkname Fn8399 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8399
func Fn8399(*base.Module) int32

//go:linkname Fn8400 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8400
func Fn8400(*base.Module, int32)

//go:linkname Fn8401 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8401
func Fn8401(*base.Module, int32, int32, int32) int32

//go:linkname Fn8404 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8404
func Fn8404(*base.Module, int32) int32

//go:linkname Fn8406 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn8406
func Fn8406(*base.Module, int32, int32, int32) int32

//go:linkname Fn8407 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn8407
func Fn8407(*base.Module, int32, int32, int32) int32

//go:linkname Fn8409 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn8409
func Fn8409(*base.Module, int32, int32, int32) int32

//go:linkname Fn8414 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn8414
func Fn8414(*base.Module, int32, int32) int32

//go:linkname Fn8415 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn8415
func Fn8415(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8417 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8417
func Fn8417(*base.Module, int32, int32, int32) int32

//go:linkname Fn8430 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn8430
func Fn8430(*base.Module, int32, int32, int32) int32

//go:linkname Fn8455 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn8455
func Fn8455(*base.Module, int32) int32

//go:linkname Fn8506 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn8506
func Fn8506(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8539 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn8539
func Fn8539(*base.Module, int32) int32

//go:linkname Fn8540 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn8540
func Fn8540(*base.Module, int32, int32)

//go:linkname Fn8541 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn8541
func Fn8541(*base.Module, int32) int32

//go:linkname Fn8544 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn8544
func Fn8544(*base.Module, int32) int32

//go:linkname Fn8546 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn8546
func Fn8546(*base.Module, int32) int32

//go:linkname Fn8621 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8622 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8622
func Fn8622(*base.Module, int32, int32, int32) int32

//go:linkname Fn8623 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8623
func Fn8623(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8644 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn8644
func Fn8644(*base.Module, int32)

//go:linkname Fn8766 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn8766
func Fn8766(*base.Module, int32, int32, int32) int32

//go:linkname Fn8767 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn8767
func Fn8767(*base.Module, int32, int32) int32

//go:linkname Fn8798 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn8798
func Fn8798(*base.Module, int32, int32) int32

//go:linkname Fn8846 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn8846
func Fn8846(*base.Module, int32)

//go:linkname Fn8853 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn8853
func Fn8853(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8900 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn8900
func Fn8900(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9039 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn9039
func Fn9039(*base.Module, int32, int32, int32)

//go:linkname Fn9040 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn9040
func Fn9040(*base.Module, int32, int32, int32)

//go:linkname Fn9067 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn9067
func Fn9067(*base.Module, int32, int32) int32

//go:linkname Fn9242 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn9242
func Fn9242(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9680 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn9680
func Fn9680(*base.Module, int32, int32, int32) int32

//go:linkname Fn10172 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn10172
func Fn10172(*base.Module, int32) int32

//go:linkname Fn10173 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn10173
func Fn10173(*base.Module, int32)

//go:linkname Fn10175 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn10175
func Fn10175(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10178 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn10178
func Fn10178(*base.Module, int32)

//go:linkname Fn10339 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn10339
func Fn10339(*base.Module, int32, int32, int32) int32

//go:linkname Fn10767 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn10767
func Fn10767(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11058 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn11058
func Fn11058(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11400 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn11400
func Fn11400(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11461 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn11461
func Fn11461(*base.Module, int32)

//go:linkname Fn11666 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11666
func Fn11666(*base.Module, int64) int32

//go:linkname Fn11702 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11702
func Fn11702(*base.Module)

//go:linkname Fn11703 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11703
func Fn11703(*base.Module, int32, int32, int32)

//go:linkname Fn11704 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11704
func Fn11704(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11706 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11706
func Fn11706(*base.Module, int32, int32, int32) int32

//go:linkname Fn11707 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11707
func Fn11707(*base.Module, int32, int32, int32) int32

//go:linkname Fn11709 github.com/syumai/go-php/internal/internal/wasm2go/p17.Fn11709
func Fn11709(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11710 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn11710
func Fn11710(*base.Module, int32, int32, int32)

//go:linkname Fn11712 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn11712
func Fn11712(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11721 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn11721
func Fn11721(*base.Module, int32, int32) int32

//go:linkname Fn11915 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn11915
func Fn11915(*base.Module, int32) int32

//go:linkname Fn11917 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn11917
func Fn11917(*base.Module, int32, int32) int32

//go:linkname Fn11918 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn11918
func Fn11918(*base.Module, int32, int32) int32

//go:linkname Fn11989 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn11989
func Fn11989(*base.Module)

//go:linkname Fn12178 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn12178
func Fn12178(*base.Module, int32) int32

//go:linkname Fn12377 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn12377
func Fn12377(*base.Module, int32, int32, int32) int32

//go:linkname Fn12386 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn12386
func Fn12386(*base.Module, int32, int32) int32

//go:linkname Fn12398 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn12398
func Fn12398(*base.Module) int32

//go:linkname Fn12408 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn12408
func Fn12408(*base.Module, int32, int32)

//go:linkname Fn12461 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn12461
func Fn12461(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn12466 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn12466
func Fn12466(*base.Module, int32, int32, int32)

//go:linkname Fn12471 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn12471
func Fn12471(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12472 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn12472
func Fn12472(*base.Module, int32, int32, int32, int32)

//go:linkname Fn12475 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn12475
func Fn12475(*base.Module, int32, int32) int32

//go:linkname Fn12515 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn12515
func Fn12515(*base.Module, int32)

//go:linkname Fn12590 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn12590
func Fn12590(*base.Module, int32, int32, int32)

//go:linkname Fn12603 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn12603
func Fn12603(*base.Module, int32, int32, int32) int32

//go:linkname Fn12705 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn12705
func Fn12705(*base.Module, int32)

//go:linkname Fn12706 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn12706
func Fn12706(*base.Module, int32)

//go:linkname Fn12791 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn12791
func Fn12791(*base.Module, int32, int32) int32

//go:linkname Fn12797 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn12797
func Fn12797(*base.Module, int32) int32

//go:linkname Fn12851 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn12851
func Fn12851(*base.Module, int32, int32) int32

//go:linkname Fn12854 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn12854
func Fn12854(*base.Module, int32, int32, int32) int32

//go:linkname Fn12888 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn12888
func Fn12888(*base.Module, int32, int32) int32

//go:linkname Fn12889 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn12889
func Fn12889(*base.Module, int32, int32) int32

//go:linkname Fn12890 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn12890
func Fn12890(*base.Module, int32, int32, int32) int32

//go:linkname Fn12897 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn12897
func Fn12897(*base.Module, int32) int32

//go:linkname Fn12912 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn12912
func Fn12912(*base.Module, int32) int32

//go:linkname Fn12913 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn12913
func Fn12913(*base.Module, int32)

//go:linkname Fn12926 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn12926
func Fn12926(*base.Module, int32, int32, int32) int32

//go:linkname Fn12928 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn12928
func Fn12928(*base.Module, int32, int32, int32) int32

//go:linkname Fn12968 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn12968
func Fn12968(*base.Module, int32, int32) int32

//go:linkname Fn12992 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn12992
func Fn12992(*base.Module, int32, int32, int32)

//go:linkname Fn13014 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn13014
func Fn13014(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13046 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn13046
func Fn13046(*base.Module, int32, int32, int32)

//go:linkname Fn13486 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn13486
func Fn13486(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13638 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn13638
func Fn13638(*base.Module, int32)

//go:linkname Fn13639 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13639
func Fn13639(*base.Module, int32, int32)

//go:linkname Fn13749 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13749
func Fn13749(*base.Module, int32, int32)

//go:linkname Fn13945 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13945
func Fn13945(*base.Module, int32, int32) int32

//go:linkname Fn14045 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn14045
func Fn14045(*base.Module, int32, int32)

//go:linkname Fn14109 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn14109
func Fn14109(*base.Module, int32)

//go:linkname Fn14116 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn14116
func Fn14116(*base.Module, int32, int32)

//go:linkname Fn14281 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn14281
func Fn14281(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14528 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn14528
func Fn14528(*base.Module, int32, int32, int32)

//go:linkname Fn14581 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn14581
func Fn14581(*base.Module, int32, int32) int32

//go:linkname Fn14603 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn14603
func Fn14603(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn14617 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn14617
func Fn14617(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn14677 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn14677
func Fn14677(*base.Module, int32) int32

//go:linkname Fn14691 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn14691
func Fn14691(*base.Module, int32, int32)

//go:linkname Fn14720 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn14720
func Fn14720(*base.Module, int32)

//go:linkname Fn14722 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn14722
func Fn14722(*base.Module, int32, int32) int32

//go:linkname Fn14790 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn14790
func Fn14790(*base.Module, int32)

//go:linkname Fn15110 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn15110
func Fn15110(*base.Module, int32, int32) int32

//go:linkname Fn15225 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn15225
func Fn15225(*base.Module, int32) int32

//go:linkname Fn15231 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn15231
func Fn15231(*base.Module, int32, int32) int32

//go:linkname Fn15238 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn15238
func Fn15238(*base.Module, int32, int32, int32, int32)

//go:linkname Fn15322 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15322
func Fn15322(*base.Module, int32, int32, int32)

//go:linkname Fn15327 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn15327
func Fn15327(*base.Module, int32, int32)

//go:linkname Fn15328 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn15328
func Fn15328(*base.Module, int32, int32)

//go:linkname Fn15332 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15332
func Fn15332(*base.Module) int32

//go:linkname Fn15333 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn15333
func Fn15333(*base.Module, int64) int32

//go:linkname Fn15335 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn15335
func Fn15335(*base.Module, int32, int64) int32

//go:linkname Fn15342 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15342
func Fn15342(*base.Module, int32, int32, int32)

//go:linkname Fn15347 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15347
func Fn15347(*base.Module, int32, int64) int32

//go:linkname Fn15348 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15348
func Fn15348(*base.Module, int32, int32, int64) int32

//go:linkname Fn15352 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn15352
func Fn15352(*base.Module, int32, int32) int32

//go:linkname Fn15354 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn15354
func Fn15354(*base.Module, int32, int32)

//go:linkname Fn15379 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn15379
func Fn15379(*base.Module, int32) int32

//go:linkname Fn15383 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn15383
func Fn15383(*base.Module, int32, int32) int32

//go:linkname Fn15384 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15384
func Fn15384(*base.Module, int32, int32, int32)

//go:linkname Fn15388 github.com/syumai/go-php/internal/internal/wasm2go/p50.Fn15388
func Fn15388(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn15392 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn15392
func Fn15392(*base.Module, int32, int32)

//go:linkname Fn15424 github.com/syumai/go-php/internal/internal/wasm2go/p42.Fn15424
func Fn15424(*base.Module, int32, int32, int32) int32

//go:linkname Fn15427 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn15427
func Fn15427(*base.Module, int32)

//go:linkname Fn15428 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn15428
func Fn15428(*base.Module, int32)

//go:linkname Fn15443 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn15443
func Fn15443(*base.Module, int32) int32

//go:linkname Fn15451 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn15451
func Fn15451(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn15453 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn15453
func Fn15453(*base.Module, int32)

//go:linkname Fn15457 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn15457
func Fn15457(*base.Module, int32, int32)

//go:linkname Fn15459 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn15459
func Fn15459(*base.Module, int32, int32, int32)

//go:linkname Fn15480 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn15480
func Fn15480(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15486 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn15486
func Fn15486(*base.Module, int32) int32

//go:linkname Fn15488 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn15488
func Fn15488(*base.Module, int32) int32

//go:linkname Fn15492 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn15492
func Fn15492(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15499 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn15499
func Fn15499(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15503 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn15503
func Fn15503(*base.Module, int32, int32, int32)

//go:linkname Fn15548 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn15548
func Fn15548(*base.Module, int32) int32

//go:linkname Fn15550 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn15550
func Fn15550(*base.Module, int32, int32) int32

//go:linkname Fn15648 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn15648
func Fn15648(*base.Module, int32, int32, int64) int32

//go:linkname Fn15651 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15651
func Fn15651(*base.Module, int32, int32) int32

//go:linkname Fn15732 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn15732
func Fn15732(*base.Module, int32, int32)

//go:linkname Fn15769 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn15769
func Fn15769(*base.Module, int32, int32) int32

//go:linkname Fn15829 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn15829
func Fn15829(*base.Module, int32)

//go:linkname Fn15860 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn15860
func Fn15860(*base.Module, int32, int32) int32

//go:linkname Fn15918 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn15918
func Fn15918(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15929 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn15929
func Fn15929(*base.Module, int32, int32, int32) int32

//go:linkname Fn15999 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn15999
func Fn15999(*base.Module, int32) int32

//go:linkname Fn16123 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn16123
func Fn16123(*base.Module, int32, int32)

//go:linkname Fn16369 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn16369
func Fn16369(*base.Module, int32)

//go:linkname Fn16370 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn16370
func Fn16370(*base.Module, int32)

//go:linkname Fn16375 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn16375
func Fn16375(*base.Module, int32)

//go:linkname Fn16443 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn16443
func Fn16443(*base.Module, int32, int32) int32

//go:linkname Fn16651 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn16651
func Fn16651(*base.Module, int32, int32)

//go:linkname Fn16691 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16691
func Fn16691(*base.Module, int32, int32, int32)

//go:linkname Fn16721 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16721
func Fn16721(*base.Module, int32, int32) int32

//go:linkname Fn16815 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn16815
func Fn16815(*base.Module, int32, int32, int32)

//go:linkname Fn16985 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn16985
func Fn16985(*base.Module, int32, int32)

//go:linkname Fn17024 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn17024
func Fn17024(*base.Module, int32)

//go:linkname Fn17026 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn17026
func Fn17026(*base.Module, int32, int32)

//go:linkname Fn17113 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn17113
func Fn17113(*base.Module, int32, int32)

//go:linkname Fn17114 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn17114
func Fn17114(*base.Module, int32, int32, int32)

//go:linkname Fn17180 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn17180
func Fn17180(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17415 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn17415
func Fn17415(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17493 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn17493
func Fn17493(*base.Module, int32, int64) int32

//go:linkname Fn17494 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn17494
func Fn17494(*base.Module, int32, int64, int32) int64

//go:linkname Fn17498 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn17498
func Fn17498(*base.Module, int32, int64, int32) int32

//go:linkname Fn17502 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn17502
func Fn17502(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17569 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn17569
func Fn17569(*base.Module, int32) int32

//go:linkname Fn17571 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn17571
func Fn17571(*base.Module, int32, int32) int32

//go:linkname Fn17617 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn17617
func Fn17617(*base.Module, int32) int32

//go:linkname Fn17647 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn17647
func Fn17647(*base.Module, int32) int32

//go:linkname Fn17654 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn17654
func Fn17654(*base.Module, int32, int32, int32) int32

//go:linkname Fn17655 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn17655
func Fn17655(*base.Module, int32, int32)

//go:linkname Fn17657 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn17657
func Fn17657(*base.Module, int32, int32, int32) int32

//go:linkname Fn17662 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn17662
func Fn17662(*base.Module, int32, int32) int32

//go:linkname Fn17663 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn17663
func Fn17663(*base.Module, int32, int32) int32

//go:linkname Fn17670 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn17670
func Fn17670(*base.Module, int32) int32

//go:linkname Fn17672 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn17672
func Fn17672(*base.Module, int32, int32, int32) int32

//go:linkname Fn17681 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn17681
func Fn17681(*base.Module, int32) int32

//go:linkname Fn17682 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn17682
func Fn17682(*base.Module, int32)

//go:linkname Fn17891 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn17891
func Fn17891(*base.Module, int32, int32, int32) int32

//go:linkname Fn17897 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn17897
func Fn17897(*base.Module, int32)
