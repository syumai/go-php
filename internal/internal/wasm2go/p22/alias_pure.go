//go:build !arm64 && !amd64

package p22

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn70 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn70
func Fn70(*base.Module, int32, int32)

//go:linkname Fn72 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn72
func Fn72(*base.Module, int32)

//go:linkname Fn75 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn75
func Fn75(*base.Module, int32, int32) int32

//go:linkname Fn77 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn77
func Fn77(*base.Module, int32, int32) int32

//go:linkname Fn183 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn183
func Fn183(*base.Module, int32) int32

//go:linkname Fn322 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn322
func Fn322(*base.Module, int32, int32) int32

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn528
func Fn528(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn540 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn540
func Fn540(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn541 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn541
func Fn541(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn542 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn542
func Fn542(*base.Module) int32

//go:linkname Fn712 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn712
func Fn712(*base.Module, int32) int32

//go:linkname Fn714 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn714
func Fn714(*base.Module, int32, int32, int32) int32

//go:linkname Fn798 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn798
func Fn798(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn885 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn885
func Fn885(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn893 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn893
func Fn893(*base.Module, int32) int32

//go:linkname Fn894 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn894
func Fn894(*base.Module, int32) int32

//go:linkname Fn896 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn896
func Fn896(*base.Module, int32, int32, int32) int32

//go:linkname Fn897 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn897
func Fn897(*base.Module, int32, int32) int32

//go:linkname Fn898 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn898
func Fn898(*base.Module, int32) int32

//go:linkname Fn899 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn899
func Fn899(*base.Module, int32, int32, int32) int32

//go:linkname Fn900 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn900
func Fn900(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1632 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn1632
func Fn1632(*base.Module, int32, int32) int32

//go:linkname Fn1644 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn1644
func Fn1644(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1649 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn1649
func Fn1649(*base.Module, int32) int32

//go:linkname Fn4421 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn4421
func Fn4421(*base.Module, int32) int32

//go:linkname Fn4475 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4475
func Fn4475(*base.Module, int32, int32) int32

//go:linkname Fn4480 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4480
func Fn4480(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4482 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn4482
func Fn4482(*base.Module, int32, int32, int32) int32

//go:linkname Fn4499 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4499
func Fn4499(*base.Module, int32, int32, int32)

//go:linkname Fn4520 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4520
func Fn4520(*base.Module, int32) int32

//go:linkname Fn4539 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4539
func Fn4539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4540 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn4540
func Fn4540(*base.Module) int32

//go:linkname Fn4571 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn4571
func Fn4571(*base.Module, int32, int32, int32) int32

//go:linkname Fn4598 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn4598
func Fn4598(*base.Module, int32)

//go:linkname Fn4600 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn4600
func Fn4600(*base.Module, int32)

//go:linkname Fn4682 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4682
func Fn4682(*base.Module, int32)

//go:linkname Fn4707 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4707
func Fn4707(*base.Module, int32) int32

//go:linkname Fn4731 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4731
func Fn4731(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4803 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn4803
func Fn4803(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4966
func Fn4966(*base.Module, int32)

//go:linkname Fn4991 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4991
func Fn4991(*base.Module) int32

//go:linkname Fn4992 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4992
func Fn4992(*base.Module) int32

//go:linkname Fn5014 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5014
func Fn5014(*base.Module, int32) int32

//go:linkname Fn5022 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5022
func Fn5022(*base.Module, int32, int32) int32

//go:linkname Fn5023 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5023
func Fn5023(*base.Module, int32) int32

//go:linkname Fn5024 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5024
func Fn5024(*base.Module, int32, int32) int32

//go:linkname Fn5031 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn5031
func Fn5031(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5047 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5047
func Fn5047(*base.Module, int32, int32, int32) int32

//go:linkname Fn5049 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn5049
func Fn5049(*base.Module, int32, float64, int32, int32)

//go:linkname Fn5050 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5050
func Fn5050(*base.Module, int32, int32, int32)

//go:linkname Fn5051 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5051
func Fn5051(*base.Module, int32, int32)

//go:linkname Fn5072 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5072
func Fn5072(*base.Module, int32, int32) int32

//go:linkname Fn5079 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5079
func Fn5079(*base.Module, int32, int32, int32) int32

//go:linkname Fn5084 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5084
func Fn5084(*base.Module, int32, int32, int32) int32

//go:linkname Fn5086 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5086
func Fn5086(*base.Module, int32, int32, int32) int32

//go:linkname Fn5136 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn5136
func Fn5136(*base.Module, int32) int32

//go:linkname Fn5138 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5138
func Fn5138(*base.Module, int32, int32)

//go:linkname Fn5145 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5145
func Fn5145(*base.Module, int32, int32, int32) int32

//go:linkname Fn5440 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5440
func Fn5440(*base.Module, int32, int32) int32

//go:linkname Fn5468 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn5468
func Fn5468(*base.Module, int32, int32) int32

//go:linkname Fn5520 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5520
func Fn5520(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5853 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn5853
func Fn5853(*base.Module, int32, int32)

//go:linkname Fn5856 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5856
func Fn5856(*base.Module, int32, int32, int32)

//go:linkname Fn5857 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn5857
func Fn5857(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5858 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5858
func Fn5858(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5859 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn5859
func Fn5859(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5863 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5863
func Fn5863(*base.Module, int32, int32) int32

//go:linkname Fn5868 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn5868
func Fn5868(*base.Module, int32, int32, int32)

//go:linkname Fn5876 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn5876
func Fn5876(*base.Module) int32

//go:linkname Fn5910 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn5910
func Fn5910(*base.Module, int32, int32) int32

//go:linkname Fn5918 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn5918
func Fn5918(*base.Module, int32)

//go:linkname Fn5988 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn5988
func Fn5988(*base.Module, int32, int32) int32

//go:linkname Fn5990 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn5990
func Fn5990(*base.Module, int32) int32

//go:linkname Fn6005 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn6005
func Fn6005(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6008 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6008
func Fn6008(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6009 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn6009
func Fn6009(*base.Module, int32, int32) int32

//go:linkname Fn6010 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn6010
func Fn6010(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6011 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn6011
func Fn6011(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6023 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn6023
func Fn6023(*base.Module, int32)

//go:linkname Fn6049 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn6049
func Fn6049(*base.Module, int32)

//go:linkname Fn6051 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6051
func Fn6051(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6054 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6054
func Fn6054(*base.Module, int32, int32, int32)

//go:linkname Fn6056 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6056
func Fn6056(*base.Module, int32) int32

//go:linkname Fn6096 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn6096
func Fn6096(*base.Module, int32) int32

//go:linkname Fn6102 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn6102
func Fn6102(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6109 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn6109
func Fn6109(*base.Module, int32, int32, int32) int32

//go:linkname Fn6112 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn6112
func Fn6112(*base.Module, int32, int32, int32) int32

//go:linkname Fn6114 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6114
func Fn6114(*base.Module, int32) int32

//go:linkname Fn6115 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn6115
func Fn6115(*base.Module, int32, int32, int32)

//go:linkname Fn6233 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn6233
func Fn6233(*base.Module, int32, int32) int32

//go:linkname Fn6237 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn6237
func Fn6237(*base.Module, int32, int32) int32

//go:linkname Fn6249 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6249
func Fn6249(*base.Module, int32)

//go:linkname Fn6253 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn6253
func Fn6253(*base.Module, int32) int32

//go:linkname Fn6261 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn6261
func Fn6261(*base.Module, int32, int32) int32

//go:linkname Fn6295 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn6295
func Fn6295(*base.Module, int32) int32

//go:linkname Fn6315 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6315
func Fn6315(*base.Module, int32) int32

//go:linkname Fn6318 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn6318
func Fn6318(*base.Module, int32)

//go:linkname Fn6331 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn6331
func Fn6331(*base.Module, int32, int32, int32) int32

//go:linkname Fn6348 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn6348
func Fn6348(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6644 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn6644
func Fn6644(*base.Module) int32

//go:linkname Fn6645 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn6645
func Fn6645(*base.Module, int32)

//go:linkname Fn6646 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn6646
func Fn6646(*base.Module, int32, int32) int32

//go:linkname Fn6768 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn6768
func Fn6768(*base.Module, int32, int32) int32

//go:linkname Fn6775 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6775
func Fn6775(*base.Module, int32, int32) int32

//go:linkname Fn6779 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn6779
func Fn6779(*base.Module, int32, int32) int32

//go:linkname Fn6792 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn6792
func Fn6792(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6795 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn6795
func Fn6795(*base.Module, int32, int32) int32

//go:linkname Fn7311 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn7311
func Fn7311(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7313 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn7313
func Fn7313(*base.Module, int32, int32, int32)

//go:linkname Fn7314 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn7314
func Fn7314(*base.Module, int32, int32, int32)

//go:linkname Fn7315 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn7315
func Fn7315(*base.Module, int32, int32)

//go:linkname Fn7316 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn7316
func Fn7316(*base.Module, int32, int32)

//go:linkname Fn7317 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn7317
func Fn7317(*base.Module, int32, int32)

//go:linkname Fn7322 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn7322
func Fn7322(*base.Module, int32, int32, int32)

//go:linkname Fn8425 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn8425
func Fn8425(*base.Module, int32)

//go:linkname Fn8429 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn8429
func Fn8429(*base.Module) int32

//go:linkname Fn8430 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn8430
func Fn8430(*base.Module, int32)

//go:linkname Fn8437 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn8437
func Fn8437(*base.Module, int32, int32, int32) int32

//go:linkname Fn8439 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn8439
func Fn8439(*base.Module, int32, int32, int32) int32

//go:linkname Fn8447 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn8447
func Fn8447(*base.Module, int32, int32, int32) int32

//go:linkname Fn11730 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn11730
func Fn11730(*base.Module, int32, int32)

//go:linkname Fn11732 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11732
func Fn11732(*base.Module)

//go:linkname Fn11733 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11733
func Fn11733(*base.Module, int32, int32, int32)

//go:linkname Fn11734 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11734
func Fn11734(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11736 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn11736
func Fn11736(*base.Module, int32, int32, int32) int32

//go:linkname Fn11740 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn11740
func Fn11740(*base.Module, int32, int32, int32)

//go:linkname Fn13602 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn13602
func Fn13602(*base.Module, int32, int32, int32) int32

//go:linkname Fn13604 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn13604
func Fn13604(*base.Module, int32, int32)

//go:linkname Fn13607 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn13607
func Fn13607(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13649 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn13649
func Fn13649(*base.Module, int32, int32, int32) int32

//go:linkname Fn13660 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13660
func Fn13660(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn13675 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn13675
func Fn13675(*base.Module, int32, int32, int32) int32

//go:linkname Fn13676 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn13676
func Fn13676(*base.Module, int32, int32) int32

//go:linkname Fn13677 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn13677
func Fn13677(*base.Module, int32, int32) int32

//go:linkname Fn13678 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn13678
func Fn13678(*base.Module, int32, int32) int32

//go:linkname Fn13680 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn13680
func Fn13680(*base.Module, int32, int32) int32

//go:linkname Fn13685 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn13685
func Fn13685(*base.Module, int32, int32) int32

//go:linkname Fn13687 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn13687
func Fn13687(*base.Module, int32)

//go:linkname Fn13694 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn13694
func Fn13694(*base.Module, int32, int32) int32

//go:linkname Fn13696 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn13696
func Fn13696(*base.Module, int32, int32) int32

//go:linkname Fn13697 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn13697
func Fn13697(*base.Module, int32, int32, int32) int32

//go:linkname Fn13706 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn13706
func Fn13706(*base.Module, int32, int32, int32) int32

//go:linkname Fn14088 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn14088
func Fn14088(*base.Module, int32, int32, int32) int32

//go:linkname Fn16235 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16235
func Fn16235(*base.Module, int32, int32)

//go:linkname Fn16244 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn16244
func Fn16244(*base.Module, int64) int32

//go:linkname Fn16258 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16258
func Fn16258(*base.Module, int32, int64) int32

//go:linkname Fn16260 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn16260
func Fn16260(*base.Module, int32, int32)

//go:linkname Fn16295 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16295
func Fn16295(*base.Module, int32, int32, int32)

//go:linkname Fn16394 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn16394
func Fn16394(*base.Module, int32, int32, int32) int32

//go:linkname Fn16397 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn16397
func Fn16397(*base.Module, int32) int32

//go:linkname Fn16416 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16416
func Fn16416(*base.Module, int32, int32)

//go:linkname Fn16443 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn16443
func Fn16443(*base.Module, int32, int32, int32) int32

//go:linkname Fn16675 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16675
func Fn16675(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16676 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16676
func Fn16676(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16752 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn16752
func Fn16752(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn16757 github.com/syumai/go-php/internal/internal/wasm2go/p6.Fn16757
func Fn16757(*base.Module, int32, int32, int32) int32

//go:linkname Fn16770 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn16770
func Fn16770(*base.Module, int32, int32) int32

//go:linkname Fn16806 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn16806
func Fn16806(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16814 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16814
func Fn16814(*base.Module, int32, int32, int32) int32

//go:linkname Fn16817 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn16817
func Fn16817(*base.Module, int32, int32, int32) int32

//go:linkname Fn16818 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn16818
func Fn16818(*base.Module, int32, int32) int32

//go:linkname Fn16819 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn16819
func Fn16819(*base.Module, int32, int32) int32

//go:linkname Fn16820 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16820
func Fn16820(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16821 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn16821
func Fn16821(*base.Module, int32, int32, int32) int32

//go:linkname Fn16822 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16822
func Fn16822(*base.Module, int32, int32)

//go:linkname Fn16823 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn16823
func Fn16823(*base.Module, int32, int32, int32)

//go:linkname Fn16824 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16824
func Fn16824(*base.Module, int32, int32)

//go:linkname Fn16825 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn16825
func Fn16825(*base.Module, int32, int32, int32)

//go:linkname Fn16826 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn16826
func Fn16826(*base.Module, int32, int32)

//go:linkname Fn16827 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn16827
func Fn16827(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17010 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn17010
func Fn17010(*base.Module, int32, int32, int32) int32

//go:linkname Fn17566 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn17566
func Fn17566(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17609 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn17609
func Fn17609(*base.Module, int32)

//go:linkname Fn17678 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn17678
func Fn17678(*base.Module, int32, int32, int32, int32)

//go:linkname Fn17704 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn17704
func Fn17704(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18325 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn18325
func Fn18325(*base.Module, int32, int32, int32, int32)

//go:linkname Fn18365 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn18365
func Fn18365(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18407 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18407
func Fn18407(*base.Module, int32) int32

//go:linkname Fn18412 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn18412
func Fn18412(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn18423 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn18423
func Fn18423(*base.Module)

//go:linkname Fn18434 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn18434
func Fn18434(*base.Module, int32) int32

//go:linkname Fn18479 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn18479
func Fn18479(*base.Module, int32) int32

//go:linkname Fn18567 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn18567
func Fn18567(*base.Module, int32) int64

//go:linkname Fn18572 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn18572
func Fn18572(*base.Module, int32, int32, int32) int32

//go:linkname Fn18574 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn18574
func Fn18574(*base.Module, int32, int32) int32

//go:linkname Fn18577 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn18577
func Fn18577(*base.Module, int32, int32) int32

//go:linkname Fn18578 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn18578
func Fn18578(*base.Module, int32, int32) int32

//go:linkname Fn18580 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18580
func Fn18580(*base.Module, int32, int32) int32

//go:linkname Fn18585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18585
func Fn18585(*base.Module, int32) int32

//go:linkname Fn18587 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn18587
func Fn18587(*base.Module, int32, int32, int32) int32

//go:linkname Fn18593 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn18593
func Fn18593(*base.Module, int32, int32) int32

//go:linkname Fn18598 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn18598
func Fn18598(*base.Module, int32)
