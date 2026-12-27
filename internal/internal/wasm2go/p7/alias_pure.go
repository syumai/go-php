//go:build !amd64 && (!arm64 || go1.27)

package p7

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn92 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn92
func Fn92(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn249 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn249
func Fn249(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn260 github.com/syumai/go-php/internal/internal/wasm2go/p50.Fn260
func Fn260(*base.Module, int32, int32, int32)

//go:linkname Fn265 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn265
func Fn265(*base.Module, int32, int32, int32) int32

//go:linkname Fn267 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn267
func Fn267(*base.Module, int32, int32, int32)

//go:linkname Fn315 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn315
func Fn315(*base.Module, int32, int32, int32)

//go:linkname Fn325 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn325
func Fn325(*base.Module, int32, int32) int32

//go:linkname Fn343 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn343
func Fn343(*base.Module, int32)

//go:linkname Fn345 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn345
func Fn345(*base.Module, int32, int32, int32)

//go:linkname Fn347 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn347
func Fn347(*base.Module, int32, int32) int32

//go:linkname Fn348 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn348
func Fn348(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn356 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn356
func Fn356(*base.Module, int32, int32, int32)

//go:linkname Fn358 github.com/syumai/go-php/internal/internal/wasm2go/p42.Fn358
func Fn358(*base.Module, int32, int32, int32) int32

//go:linkname Fn360 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn360
func Fn360(*base.Module, int32, int32)

//go:linkname Fn365 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn365
func Fn365(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn366 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn366
func Fn366(*base.Module, int32) int32

//go:linkname Fn367 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn367
func Fn367(*base.Module, int32, int32)

//go:linkname Fn369 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn369
func Fn369(*base.Module, int32, int32)

//go:linkname Fn372 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn372
func Fn372(*base.Module, int32)

//go:linkname Fn373 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn373
func Fn373(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn376 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn376
func Fn376(*base.Module, int32)

//go:linkname Fn378 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn378
func Fn378(*base.Module, int32)

//go:linkname Fn380 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn380
func Fn380(*base.Module, int32)

//go:linkname Fn381 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn381
func Fn381(*base.Module, int32) int32

//go:linkname Fn382 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn382
func Fn382(*base.Module, int32, int32, int32) int32

//go:linkname Fn383 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn383
func Fn383(*base.Module, int32, int32)

//go:linkname Fn384 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn384
func Fn384(*base.Module, int32)

//go:linkname Fn400 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn400
func Fn400(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn402 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn402
func Fn402(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn405 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn405
func Fn405(*base.Module, int32, int32, float64, int32)

//go:linkname Fn417 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn417
func Fn417(*base.Module, int32)

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn528
func Fn528(*base.Module, int32, int32)

//go:linkname Fn575 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn575
func Fn575(*base.Module, int32) int32

//go:linkname Fn583 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn583
func Fn583(*base.Module, int32, int32, int32) int32

//go:linkname Fn586 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn586
func Fn586(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn591 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn591
func Fn591(*base.Module, int32, int32) int32

//go:linkname Fn602 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn602
func Fn602(*base.Module, int32)

//go:linkname Fn760 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn760
func Fn760(*base.Module, int32, int32, int32) int32

//go:linkname Fn762 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn762
func Fn762(*base.Module, int32, int32, int32)

//go:linkname Fn763 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn763
func Fn763(*base.Module, int32) int32

//go:linkname Fn771 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn771
func Fn771(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn782 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn782
func Fn782(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1373 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn1373
func Fn1373(*base.Module, int32, int32) int32

//go:linkname Fn1927 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn1927
func Fn1927(*base.Module, int32, int32, int32) int32

//go:linkname Fn3149 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn3149
func Fn3149(*base.Module, int32, int32) int32

//go:linkname Fn3201 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn3201
func Fn3201(*base.Module, int32, int32) int32

//go:linkname Fn3210 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn3210
func Fn3210(*base.Module, int32) int32

//go:linkname Fn3219 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn3219
func Fn3219(*base.Module, int32, int32, int32) int32

//go:linkname Fn3248 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn3248
func Fn3248(*base.Module, int32, int32, int32) int32

//go:linkname Fn4420 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4420
func Fn4420(*base.Module, int32, int32) int32

//go:linkname Fn4455 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4455
func Fn4455(*base.Module)

//go:linkname Fn4464 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4464
func Fn4464(*base.Module, int32, int32, int32)

//go:linkname Fn4466 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4466
func Fn4466(*base.Module, int32, int32, int32)

//go:linkname Fn4468 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4468
func Fn4468(*base.Module)

//go:linkname Fn4469 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn4469
func Fn4469(*base.Module)

//go:linkname Fn4470 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn4470
func Fn4470(*base.Module, int32, int32, int32)

//go:linkname Fn4485 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4485
func Fn4485(*base.Module, int32) int32

//go:linkname Fn4501 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn4501
func Fn4501(*base.Module, int32, int32, int32) int32

//go:linkname Fn4502 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4502
func Fn4502(*base.Module, int32, int32) int32

//go:linkname Fn4503 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4503
func Fn4503(*base.Module, int32, int32) int32

//go:linkname Fn4504 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4504
func Fn4504(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4508 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4508
func Fn4508(*base.Module, int32) int32

//go:linkname Fn4536 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn4536
func Fn4536(*base.Module, int32, int32, int32) int32

//go:linkname Fn4537 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn4537
func Fn4537(*base.Module, int32, int32, int32) int32

//go:linkname Fn4548 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn4548
func Fn4548(*base.Module, int32, int32, int32) int32

//go:linkname Fn4549 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4549
func Fn4549(*base.Module, int32, int32) int32

//go:linkname Fn4551 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn4551
func Fn4551(*base.Module, int32, int32) int32

//go:linkname Fn4559 github.com/syumai/go-php/internal/internal/wasm2go/p42.Fn4559
func Fn4559(*base.Module, int32, int32) int32

//go:linkname Fn4562 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn4562
func Fn4562(*base.Module, int32, int32) int32

//go:linkname Fn4563 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn4563
func Fn4563(*base.Module, int32)

//go:linkname Fn4565 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4565
func Fn4565(*base.Module, int32)

//go:linkname Fn4646 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4646
func Fn4646(*base.Module, int32)

//go:linkname Fn4647 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4647
func Fn4647(*base.Module, int32)

//go:linkname Fn4651 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4651
func Fn4651(*base.Module, int32)

//go:linkname Fn4653 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4653
func Fn4653(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4671 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn4671
func Fn4671(*base.Module, int32) int32

//go:linkname Fn4685 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn4685
func Fn4685(*base.Module, int32) int32

//go:linkname Fn4695 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn4695
func Fn4695(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4708 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4708
func Fn4708(*base.Module, int32, int32) int32

//go:linkname Fn4729 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn4729
func Fn4729(*base.Module, int32, int32) int32

//go:linkname Fn4767 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4767
func Fn4767(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4768 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4768
func Fn4768(*base.Module, int32) int32

//go:linkname Fn4776 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn4776
func Fn4776(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4777 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4777
func Fn4777(*base.Module) int32

//go:linkname Fn4778 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn4778
func Fn4778(*base.Module, int32) int32

//go:linkname Fn4785 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4785
func Fn4785(*base.Module, int32)

//go:linkname Fn4790 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4790
func Fn4790(*base.Module, int32, int32) int32

//go:linkname Fn4792 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4792
func Fn4792(*base.Module, int32, int32, int32) int32

//go:linkname Fn4793 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn4793
func Fn4793(*base.Module, int32, int32, int32) int32

//go:linkname Fn4794 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4794
func Fn4794(*base.Module, int32) int32

//go:linkname Fn4798 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4798
func Fn4798(*base.Module, int32, int32, int32) int32

//go:linkname Fn4811 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4811
func Fn4811(*base.Module, int32) int32

//go:linkname Fn4813 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn4813
func Fn4813(*base.Module, int32)

//go:linkname Fn4814 github.com/syumai/go-php/internal/internal/wasm2go/p13.Fn4814
func Fn4814(*base.Module, int32, int32)

//go:linkname Fn4824 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4824
func Fn4824(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4825 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4825
func Fn4825(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4826 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn4826
func Fn4826(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4831 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn4831
func Fn4831(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4838 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4838
func Fn4838(*base.Module, int32) int32

//go:linkname Fn4839 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn4839
func Fn4839(*base.Module, int32, int32, int32)

//go:linkname Fn4850 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn4850
func Fn4850(*base.Module, int32, int32, int32)

//go:linkname Fn4851 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn4851
func Fn4851(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4862 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4862
func Fn4862(*base.Module, int32) int32

//go:linkname Fn4882 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn4882
func Fn4882(*base.Module, int32, int32, int32)

//go:linkname Fn4892 github.com/syumai/go-php/internal/internal/wasm2go/p50.Fn4892
func Fn4892(*base.Module, int32, int32, int32)

//go:linkname Fn4894 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4894
func Fn4894(*base.Module, int32) int32

//go:linkname Fn4895 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn4895
func Fn4895(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4899 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4899
func Fn4899(*base.Module, int32, int32)

//go:linkname Fn4901 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4901
func Fn4901(*base.Module, int32, int32)

//go:linkname Fn4902 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn4902
func Fn4902(*base.Module, int32, int32, int32)

//go:linkname Fn4903 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn4903
func Fn4903(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4904 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn4904
func Fn4904(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4905 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4905
func Fn4905(*base.Module, int32) int32

//go:linkname Fn4908 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4908
func Fn4908(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4909 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4909
func Fn4909(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4911 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4911
func Fn4911(*base.Module, int32, int32, int32) int32

//go:linkname Fn4912 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4912
func Fn4912(*base.Module, int32, int32, int32) int32

//go:linkname Fn4913 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn4913
func Fn4913(*base.Module, int32, int32, int32)

//go:linkname Fn4915 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn4915
func Fn4915(*base.Module, int32, int32) int32

//go:linkname Fn4916 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4916
func Fn4916(*base.Module, int32, int32) int32

//go:linkname Fn4920 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn4920
func Fn4920(*base.Module, int32) int32

//go:linkname Fn4928 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4928
func Fn4928(*base.Module, int32) int32

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4930
func Fn4930(*base.Module, int32)

//go:linkname Fn4956 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4956
func Fn4956(*base.Module) int32

//go:linkname Fn4968 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4968
func Fn4968(*base.Module) int32

//go:linkname Fn4975 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4975
func Fn4975(*base.Module, int32)

//go:linkname Fn4978 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4978
func Fn4978(*base.Module, int32) int32

//go:linkname Fn4979 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn4979
func Fn4979(*base.Module, int32, int32) int32

//go:linkname Fn4985 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4985
func Fn4985(*base.Module, int32, int32) int32

//go:linkname Fn4986 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn4986
func Fn4986(*base.Module, int32, int32) int32

//go:linkname Fn10404 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn10404
func Fn10404(*base.Module, int32, int32)

//go:linkname Fn10583 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn10583
func Fn10583(*base.Module, int32, int32, int32) int32

//go:linkname Fn10596 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn10596
func Fn10596(*base.Module, int32) int32

//go:linkname Fn10607 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn10607
func Fn10607(*base.Module, int32) int32

//go:linkname Fn10608 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn10608
func Fn10608(*base.Module, int32)
