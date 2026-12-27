//go:build !amd64 && (!arm64 || go1.27)

package p19

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn252 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn252
func Fn252(*base.Module, int32) int32

//go:linkname Fn266 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn266
func Fn266(*base.Module, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn268
func Fn268(*base.Module, int32, int32, int32)

//go:linkname Fn418 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn418
func Fn418(*base.Module, int32)

//go:linkname Fn576 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn576
func Fn576(*base.Module, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn584
func Fn584(*base.Module, int32, int32, int32) int32

//go:linkname Fn587 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn587
func Fn587(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn592 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn592
func Fn592(*base.Module, int32, int32) int32

//go:linkname Fn603 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn603
func Fn603(*base.Module, int32)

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

//go:linkname Fn4455 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn4455
func Fn4455(*base.Module, int32, int32) int32

//go:linkname Fn4501 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4501
func Fn4501(*base.Module, int32, int32, int32)

//go:linkname Fn4520 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4520
func Fn4520(*base.Module, int32) int32

//go:linkname Fn4536 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn4536
func Fn4536(*base.Module, int32, int32, int32) int32

//go:linkname Fn4539 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4539
func Fn4539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4543 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4543
func Fn4543(*base.Module, int32) int32

//go:linkname Fn4571 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn4571
func Fn4571(*base.Module, int32, int32, int32) int32

//go:linkname Fn4583 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn4583
func Fn4583(*base.Module, int32, int32, int32) int32

//go:linkname Fn4600 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn4600
func Fn4600(*base.Module, int32)

//go:linkname Fn4682 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4682
func Fn4682(*base.Module, int32)

//go:linkname Fn4688 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4688
func Fn4688(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4707 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4707
func Fn4707(*base.Module, int32) int32

//go:linkname Fn4721 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4721
func Fn4721(*base.Module, int32) int32

//go:linkname Fn4731 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4731
func Fn4731(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4765 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4765
func Fn4765(*base.Module, int32, int32) int32

//go:linkname Fn4803 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn4803
func Fn4803(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4804 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4804
func Fn4804(*base.Module, int32) int32

//go:linkname Fn4812 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4812
func Fn4812(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4813 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4813
func Fn4813(*base.Module) int32

//go:linkname Fn4814 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4814
func Fn4814(*base.Module, int32) int32

//go:linkname Fn4821 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4821
func Fn4821(*base.Module, int32)

//go:linkname Fn4826 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn4826
func Fn4826(*base.Module, int32, int32) int32

//go:linkname Fn4828 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4828
func Fn4828(*base.Module, int32, int32, int32) int32

//go:linkname Fn4829 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4829
func Fn4829(*base.Module, int32, int32, int32) int32

//go:linkname Fn4830 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4830
func Fn4830(*base.Module, int32) int32

//go:linkname Fn4834 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4834
func Fn4834(*base.Module, int32, int32, int32) int32

//go:linkname Fn4847 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn4847
func Fn4847(*base.Module, int32) int32

//go:linkname Fn4849 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4849
func Fn4849(*base.Module, int32)

//go:linkname Fn4850 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn4850
func Fn4850(*base.Module, int32, int32)

//go:linkname Fn4860 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4860
func Fn4860(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4861 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4861
func Fn4861(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4862 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4862
func Fn4862(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4867 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4867
func Fn4867(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4874 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4874
func Fn4874(*base.Module, int32) int32

//go:linkname Fn4875 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn4875
func Fn4875(*base.Module, int32, int32, int32)

//go:linkname Fn4886 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn4886
func Fn4886(*base.Module, int32, int32, int32)

//go:linkname Fn4887 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn4887
func Fn4887(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4898 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4898
func Fn4898(*base.Module, int32) int32

//go:linkname Fn4918 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4918
func Fn4918(*base.Module, int32, int32, int32)

//go:linkname Fn4928 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4928
func Fn4928(*base.Module, int32, int32, int32)

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4930
func Fn4930(*base.Module, int32) int32

//go:linkname Fn4931 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4931
func Fn4931(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4935 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4935
func Fn4935(*base.Module, int32, int32)

//go:linkname Fn4937 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn4937
func Fn4937(*base.Module, int32, int32)

//go:linkname Fn4938 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4938
func Fn4938(*base.Module, int32, int32, int32)

//go:linkname Fn4939 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4939
func Fn4939(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4940 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn4940
func Fn4940(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4941 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4941
func Fn4941(*base.Module, int32) int32

//go:linkname Fn4944 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4944
func Fn4944(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4945 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4945
func Fn4945(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4947 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn4947
func Fn4947(*base.Module, int32, int32, int32) int32

//go:linkname Fn4948 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4948
func Fn4948(*base.Module, int32, int32, int32) int32

//go:linkname Fn4949 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4949
func Fn4949(*base.Module, int32, int32, int32)

//go:linkname Fn4951 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4951
func Fn4951(*base.Module, int32, int32) int32

//go:linkname Fn4952 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4952
func Fn4952(*base.Module, int32, int32) int32

//go:linkname Fn4956 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4956
func Fn4956(*base.Module, int32) int32

//go:linkname Fn4964 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4964
func Fn4964(*base.Module, int32) int32

//go:linkname Fn4966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4966
func Fn4966(*base.Module, int32)

//go:linkname Fn5057 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn5057
func Fn5057(*base.Module, int32, int32) int32

//go:linkname Fn5058 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5058
func Fn5058(*base.Module, int32) int32

//go:linkname Fn5143 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5143
func Fn5143(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5151 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5151
func Fn5151(*base.Module, int32, int32, int32)

//go:linkname Fn5186 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5186
func Fn5186(*base.Module, int32, int32) int32

//go:linkname Fn5188 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5188
func Fn5188(*base.Module, int32)

//go:linkname Fn5201 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn5201
func Fn5201(*base.Module, int32) int32

//go:linkname Fn5205 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn5205
func Fn5205(*base.Module, int32, int32, int32) int32

//go:linkname Fn5268 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5268
func Fn5268(*base.Module, int32, int32)

//go:linkname Fn5276 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5276
func Fn5276(*base.Module, int32, int32, int32) int32

//go:linkname Fn5281 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5281
func Fn5281(*base.Module, int32)

//go:linkname Fn5325 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5325
func Fn5325(*base.Module, int32, int32) int32

//go:linkname Fn5379 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5379
func Fn5379(*base.Module, int32)

//go:linkname Fn5431 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn5431
func Fn5431(*base.Module, int32)

//go:linkname Fn5433 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn5433
func Fn5433(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5436 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn5436
func Fn5436(*base.Module, int32)

//go:linkname Fn5438 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn5438
func Fn5438(*base.Module, int32)

//go:linkname Fn5440 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5440
func Fn5440(*base.Module, int32, int32) int32

//go:linkname Fn5450 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5450
func Fn5450(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5463 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5463
func Fn5463(*base.Module, int32, int32) int32

//go:linkname Fn5466 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5466
func Fn5466(*base.Module, int32, int32) int32

//go:linkname Fn5470 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5470
func Fn5470(*base.Module, int32)

//go:linkname Fn5478 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn5478
func Fn5478(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5484 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5484
func Fn5484(*base.Module, int32, int32, int32) int32

//go:linkname Fn5492 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn5492
func Fn5492(*base.Module, int32, int32, int32) int32

//go:linkname Fn5497 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn5497
func Fn5497(*base.Module, int32, int32, int32) int32

//go:linkname Fn5509 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5509
func Fn5509(*base.Module, int32, int32)

//go:linkname Fn5515 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5515
func Fn5515(*base.Module, int32, int32) int32

//go:linkname Fn5520 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5520
func Fn5520(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5522 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5522
func Fn5522(*base.Module, int32)

//go:linkname Fn5537 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5537
func Fn5537(*base.Module, int32)

//go:linkname Fn5544 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5544
func Fn5544(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5555 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5555
func Fn5555(*base.Module, int32)

//go:linkname Fn5556 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5556
func Fn5556(*base.Module, int32, int32)

//go:linkname Fn5558 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn5558
func Fn5558(*base.Module, int32)

//go:linkname Fn5559 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn5559
func Fn5559(*base.Module, int32)

//go:linkname Fn5562 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn5562
func Fn5562(*base.Module, int32, int32)

//go:linkname Fn5577 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn5577
func Fn5577(*base.Module, int32, int32, int32) int32

//go:linkname Fn5580 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5580
func Fn5580(*base.Module, int32) int32

//go:linkname Fn5582 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5582
func Fn5582(*base.Module, int32, int32) int32

//go:linkname Fn5607 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5607
func Fn5607(*base.Module, int32)

//go:linkname Fn5637 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5637
func Fn5637(*base.Module, int32) int32

//go:linkname Fn5638 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5638
func Fn5638(*base.Module, int32) int32

//go:linkname Fn5643 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn5643
func Fn5643(*base.Module, int32)

//go:linkname Fn5693 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5693
func Fn5693(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5694 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5694
func Fn5694(*base.Module, int32, int32)

//go:linkname Fn5697 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5697
func Fn5697(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5699 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn5699
func Fn5699(*base.Module, int32, int32, int32) int32

//go:linkname Fn5700 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5700
func Fn5700(*base.Module, int32)

//go:linkname Fn5702 github.com/syumai/go-php/internal/internal/wasm2go/p42.Fn5702
func Fn5702(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6046 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn6046
func Fn6046(*base.Module)

//go:linkname Fn6049 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn6049
func Fn6049(*base.Module, int32)

//go:linkname Fn6051 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6051
func Fn6051(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6054 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6054
func Fn6054(*base.Module, int32, int32, int32)

//go:linkname Fn6056 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6056
func Fn6056(*base.Module, int32) int32

//go:linkname Fn6059 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn6059
func Fn6059(*base.Module, int32)

//go:linkname Fn6068 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn6068
func Fn6068(*base.Module, int32)

//go:linkname Fn6070 github.com/syumai/go-php/internal/internal/wasm2go/p6.Fn6070
func Fn6070(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6080 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn6080
func Fn6080(*base.Module, int32)

//go:linkname Fn6081 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6081
func Fn6081(*base.Module) int32

//go:linkname Fn6091 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn6091
func Fn6091(*base.Module, int32, int32) int32

//go:linkname Fn6113 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn6113
func Fn6113(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6148 github.com/syumai/go-php/internal/internal/wasm2go/p6.Fn6148
func Fn6148(*base.Module, int32) int32

//go:linkname Fn6160 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn6160
func Fn6160(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6167 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn6167
func Fn6167(*base.Module, int32, int32, int32)

//go:linkname Fn11713 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn11713
func Fn11713(*base.Module, int32)

//go:linkname Fn11740 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn11740
func Fn11740(*base.Module, int32, int32, int32)

//go:linkname Fn11751 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn11751
func Fn11751(*base.Module, int32, int32) int32

//go:linkname Fn16233 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16233
func Fn16233(*base.Module, int32, int32, int32)

//go:linkname Fn16238 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16238
func Fn16238(*base.Module, int32, int32)

//go:linkname Fn16241 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn16241
func Fn16241(*base.Module, int32, int32)

//go:linkname Fn16248 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16248
func Fn16248(*base.Module, int32, int32, int32)

//go:linkname Fn16251 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16251
func Fn16251(*base.Module, int32, int32) int32

//go:linkname Fn16253 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16253
func Fn16253(*base.Module, int32, int32, int32)

//go:linkname Fn16258 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16258
func Fn16258(*base.Module, int32, int64) int32

//go:linkname Fn16261 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16261
func Fn16261(*base.Module, int32) int32

//go:linkname Fn16291 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn16291
func Fn16291(*base.Module, int32) int32

//go:linkname Fn16292 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16292
func Fn16292(*base.Module, int32, int32)

//go:linkname Fn16293 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn16293
func Fn16293(*base.Module, int32) int32

//go:linkname Fn16294 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn16294
func Fn16294(*base.Module, int32, int32) int32

//go:linkname Fn16295 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16295
func Fn16295(*base.Module, int32, int32, int32)

//go:linkname Fn16296 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16296
func Fn16296(*base.Module, int32, int32, int32) int32

//go:linkname Fn16297 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16297
func Fn16297(*base.Module, int32, int32, int32)

//go:linkname Fn16298 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn16298
func Fn16298(*base.Module, int32, int64)

//go:linkname Fn16299 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn16299
func Fn16299(*base.Module, int32, int32, int64, int32, int32) int32

//go:linkname Fn16300 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn16300
func Fn16300(*base.Module, int32)

//go:linkname Fn16301 github.com/syumai/go-php/internal/internal/wasm2go/p3.Fn16301
func Fn16301(*base.Module, int32) int32

//go:linkname Fn16302 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn16302
func Fn16302(*base.Module, int32) int32

//go:linkname Fn18572 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn18572
func Fn18572(*base.Module, int32, int32, int32) int32

//go:linkname Fn18585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18585
func Fn18585(*base.Module, int32) int32

//go:linkname Fn18597 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn18597
func Fn18597(*base.Module, int32) int32

//go:linkname Fn18598 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn18598
func Fn18598(*base.Module, int32)

//go:linkname Fn18600 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn18600
func Fn18600(*base.Module, int32, int32) int32
