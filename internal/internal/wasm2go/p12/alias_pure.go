//go:build !arm64 && !amd64

package p12

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn316 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn316
func Fn316(*base.Module, int32, int32, int32)

//go:linkname Fn401 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn401
func Fn401(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn403 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn403
func Fn403(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn763 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn763
func Fn763(*base.Module, int32, int32, int32) int32

//go:linkname Fn765 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn765
func Fn765(*base.Module, int32, int32, int32)

//go:linkname Fn766 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn766
func Fn766(*base.Module, int32) int32

//go:linkname Fn774 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn774
func Fn774(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn787 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn787
func Fn787(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2092 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn2092
func Fn2092(*base.Module, int32, int32, int32) int32

//go:linkname Fn2093 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn2093
func Fn2093(*base.Module, int32, int32, int32) int32

//go:linkname Fn2099 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn2099
func Fn2099(*base.Module, int32, int32, int32) int32

//go:linkname Fn4506 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn4506
func Fn4506(*base.Module, int32, int32, int32) int32

//go:linkname Fn4934 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4934
func Fn4934(*base.Module, int32) int32

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4936
func Fn4936(*base.Module, int32)

//go:linkname Fn4996 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4996
func Fn4996(*base.Module, int32) int32

//go:linkname Fn4997 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4997
func Fn4997(*base.Module, int32, int32) int32

//go:linkname Fn5027 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5027
func Fn5027(*base.Module, int32, int32) int32

//go:linkname Fn5028 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5028
func Fn5028(*base.Module, int32) int32

//go:linkname Fn5042 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5045 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn5045
func Fn5045(*base.Module, int32, int32) int32

//go:linkname Fn5107 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5107
func Fn5107(*base.Module, int32, int32) int32

//go:linkname Fn5115 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5115
func Fn5115(*base.Module, int32, int32, int32) int32

//go:linkname Fn5118 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn5118
func Fn5118(*base.Module, int32, int32) int32

//go:linkname Fn5158 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5158
func Fn5158(*base.Module, int32)

//go:linkname Fn5169 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn5169
func Fn5169(*base.Module, int32) int32

//go:linkname Fn5182 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn5182
func Fn5182(*base.Module, int32) int32

//go:linkname Fn5352 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5352
func Fn5352(*base.Module, int32, int32) int32

//go:linkname Fn5361 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn5361
func Fn5361(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5389 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn5389
func Fn5389(*base.Module, int32, int32) int32

//go:linkname Fn5401 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5401
func Fn5401(*base.Module, int32)

//go:linkname Fn5408 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5408
func Fn5408(*base.Module, int32)

//go:linkname Fn5440 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5440
func Fn5440(*base.Module, int32)

//go:linkname Fn5461 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn5461
func Fn5461(*base.Module, int32) int32

//go:linkname Fn5471 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5471
func Fn5471(*base.Module, int32, int32) int32

//go:linkname Fn5477 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5477
func Fn5477(*base.Module, int32, int32) int32

//go:linkname Fn5490 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn5490
func Fn5490(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5507 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5507
func Fn5507(*base.Module, int32)

//go:linkname Fn5512 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5512
func Fn5512(*base.Module, int32, int32, int32) int32

//go:linkname Fn5817 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn5817
func Fn5817(*base.Module, int32)

//go:linkname Fn5826 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5826
func Fn5826(*base.Module, int32, int32, int32)

//go:linkname Fn5828 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5828
func Fn5828(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5829 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn5829
func Fn5829(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5838 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn5838
func Fn5838(*base.Module, int32, int32, int32)

//go:linkname Fn5844 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5844
func Fn5844(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5845 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5845
func Fn5845(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5846 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5846
func Fn5846(*base.Module) int32

//go:linkname Fn5984 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5984
func Fn5984(*base.Module) int32

//go:linkname Fn5993 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn5993
func Fn5993(*base.Module, int32)

//go:linkname Fn5995 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn5995
func Fn5995(*base.Module, int32) int32

//go:linkname Fn5996 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn5996
func Fn5996(*base.Module, int32) int32

//go:linkname Fn6003 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn6003
func Fn6003(*base.Module, int32, int32) int32

//go:linkname Fn6005 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn6005
func Fn6005(*base.Module, int32) int32

//go:linkname Fn6050 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn6050
func Fn6050(*base.Module, int32)

//go:linkname Fn6051 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6051
func Fn6051(*base.Module) int32

//go:linkname Fn6073 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn6073
func Fn6073(*base.Module, int32, int32, int32) int32

//go:linkname Fn6074 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn6074
func Fn6074(*base.Module, int32, int32) int32

//go:linkname Fn6135 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn6135
func Fn6135(*base.Module, int32, int32, int32) int32

//go:linkname Fn6136 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn6136
func Fn6136(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10144 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn10144
func Fn10144(*base.Module, int32, int32)

//go:linkname Fn13564 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13564
func Fn13564(*base.Module, int32, int32) int32

//go:linkname Fn13568 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13568
func Fn13568(*base.Module, int32, int32)

//go:linkname Fn13639 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13639
func Fn13639(*base.Module, int32, int32)

//go:linkname Fn13641 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13641
func Fn13641(*base.Module, int32, int32) int32

//go:linkname Fn13645 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn13645
func Fn13645(*base.Module, int32, int32)

//go:linkname Fn13647 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13647
func Fn13647(*base.Module, int32, int32)

//go:linkname Fn13653 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn13653
func Fn13653(*base.Module, int32, int32)

//go:linkname Fn13654 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn13654
func Fn13654(*base.Module, int32, int32)

//go:linkname Fn13657 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13657
func Fn13657(*base.Module, int32, int32, int32)

//go:linkname Fn13660 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn13660
func Fn13660(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13661 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn13661
func Fn13661(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13663 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn13663
func Fn13663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13665 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn13665
func Fn13665(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn13667 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn13667
func Fn13667(*base.Module, int32, int32, int32) int32

//go:linkname Fn13678 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn13678
func Fn13678(*base.Module, int32, int32, int32)

//go:linkname Fn13679 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn13679
func Fn13679(*base.Module, int32, int32)

//go:linkname Fn13680 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn13680
func Fn13680(*base.Module, int32, int32)

//go:linkname Fn13681 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn13681
func Fn13681(*base.Module, int32, int32)

//go:linkname Fn13682 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn13682
func Fn13682(*base.Module, int32, int32, int32, int32)

//go:linkname Fn13686 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn13686
func Fn13686(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn13687 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn13687
func Fn13687(*base.Module, int32, int32, int32)

//go:linkname Fn13688 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn13688
func Fn13688(*base.Module, int32, int32, int32)

//go:linkname Fn13689 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn13689
func Fn13689(*base.Module, int32, int32, int32)

//go:linkname Fn13690 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn13690
func Fn13690(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn13691 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn13691
func Fn13691(*base.Module, int32, int32)

//go:linkname Fn13747 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn13747
func Fn13747(*base.Module, int32) int32

//go:linkname Fn13748 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13748
func Fn13748(*base.Module, int32) int32

//go:linkname Fn15322 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15322
func Fn15322(*base.Module, int32, int32, int32)

//go:linkname Fn15327 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn15327
func Fn15327(*base.Module, int32, int32)

//go:linkname Fn15328 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn15328
func Fn15328(*base.Module, int32, int32)

//go:linkname Fn15347 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15347
func Fn15347(*base.Module, int32, int64) int32

//go:linkname Fn15384 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15384
func Fn15384(*base.Module, int32, int32, int32)

//go:linkname Fn15485 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn15485
func Fn15485(*base.Module, int32, int32) int32

//go:linkname Fn15505 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn15505
func Fn15505(*base.Module, int32, int32)

//go:linkname Fn15530 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn15530
func Fn15530(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15550 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn15550
func Fn15550(*base.Module, int32, int32) int32

//go:linkname Fn15769 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn15769
func Fn15769(*base.Module, int32, int32) int32

//go:linkname Fn15770 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn15770
func Fn15770(*base.Module, int32, int32) int32

//go:linkname Fn15860 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn15860
func Fn15860(*base.Module, int32, int32) int32

//go:linkname Fn15892 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn15892
func Fn15892(*base.Module, int32, int32, int32)

//go:linkname Fn15899 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn15899
func Fn15899(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn15918 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn15918
func Fn15918(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn15929 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn15929
func Fn15929(*base.Module, int32, int32, int32) int32

//go:linkname Fn15937 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn15937
func Fn15937(*base.Module, int32, int32, int32) int32

//go:linkname Fn16075 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn16075
func Fn16075(*base.Module, int32, int32, int32)

//go:linkname Fn16098 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn16098
func Fn16098(*base.Module, int32, int32)

//go:linkname Fn16104 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn16104
func Fn16104(*base.Module, int32, int32)

//go:linkname Fn16108 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn16108
func Fn16108(*base.Module, int32, int32, int32) int32

//go:linkname Fn16109 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn16109
func Fn16109(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16110 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn16110
func Fn16110(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17474 github.com/syumai/go-php/internal/internal/wasm2go/p7.Fn17474
func Fn17474(*base.Module, int32, int32)

//go:linkname Fn17639 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn17639
func Fn17639(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn17641 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn17641
func Fn17641(*base.Module, int32, int32, int32) int32

//go:linkname Fn17663 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn17663
func Fn17663(*base.Module, int32, int32) int32

//go:linkname Fn17670 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn17670
func Fn17670(*base.Module, int32) int32

//go:linkname Fn17682 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn17682
func Fn17682(*base.Module, int32)

//go:linkname Fn17891 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn17891
func Fn17891(*base.Module, int32, int32, int32) int32
