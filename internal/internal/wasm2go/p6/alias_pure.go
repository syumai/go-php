//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn92 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn92
func Fn92(*base.Module, int32, int32) float64

//go:linkname Fn119 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn119
func Fn119(*base.Module, int32, int32, int32)

//go:linkname Fn127 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn127
func Fn127(*base.Module, int32, int32, int32) int32

//go:linkname Fn157 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn157
func Fn157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn168 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn168
func Fn168(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn170 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn170
func Fn170(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn173 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn173
func Fn173(*base.Module, int32, int32, float64, int32)

//go:linkname Fn195 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn195
func Fn195(*base.Module, int32, int32, int32) int32

//go:linkname Fn301 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn301
func Fn301(*base.Module, int32, int32) int32

//go:linkname Fn302 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn302
func Fn302(*base.Module, int32, int32, int32)

//go:linkname Fn397 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn397
func Fn397(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn399 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn399
func Fn399(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn426 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn426
func Fn426(*base.Module, int32, int32) int32

//go:linkname Fn528 github.com/syumai/go-php/internal/internal/wasm2go/p11.Fn528
func Fn528(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn529 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn529
func Fn529(*base.Module, int32, int32, int32) int32

//go:linkname Fn530 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn530
func Fn530(*base.Module, int32, int32) int32

//go:linkname Fn539 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn539
func Fn539(*base.Module, int32)

//go:linkname Fn542 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn542
func Fn542(*base.Module, int32, int32)

//go:linkname Fn1161 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn1161
func Fn1161(*base.Module, int32, int32) int32

//go:linkname Fn1306 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn1306
func Fn1306(*base.Module, int32, int32, int32) int32

//go:linkname Fn1357 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn1357
func Fn1357(*base.Module, int32, int32, int32)

//go:linkname Fn1360 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn1360
func Fn1360(*base.Module, int32, int32, int32)

//go:linkname Fn1362 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn1362
func Fn1362(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1607 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1607
func Fn1607(*base.Module, int32) int32

//go:linkname Fn1608 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1608
func Fn1608(*base.Module, int32, int32) int32

//go:linkname Fn1610 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1610
func Fn1610(*base.Module, int32) int32

//go:linkname Fn1623 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1623
func Fn1623(*base.Module, int32) int32

//go:linkname Fn1624 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn1624
func Fn1624(*base.Module, int32, int32, int32) int32

//go:linkname Fn1829 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1829
func Fn1829(*base.Module, int32, int32)

//go:linkname Fn1831 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1831
func Fn1831(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1832 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1832
func Fn1832(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1836 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn1836
func Fn1836(*base.Module, int32, int32) int32

//go:linkname Fn1837 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1837
func Fn1837(*base.Module, int32, int32, int32) int32

//go:linkname Fn1838 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1838
func Fn1838(*base.Module, int32)

//go:linkname Fn1840 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn1840
func Fn1840(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1841 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1841
func Fn1841(*base.Module, int32, int32) int32

//go:linkname Fn1842 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn1842
func Fn1842(*base.Module, int32, int32, int32) int32

//go:linkname Fn1843 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1843
func Fn1843(*base.Module, int32, int32) int32

//go:linkname Fn1844 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1844
func Fn1844(*base.Module, int32, int32)

//go:linkname Fn1845 github.com/syumai/go-php/internal/internal/wasm2go/p13.Fn1845
func Fn1845(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1846 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1846
func Fn1846(*base.Module, int32, int32, int32) int32

//go:linkname Fn1848 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1848
func Fn1848(*base.Module, int32, int32) int32

//go:linkname Fn1849 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1849
func Fn1849(*base.Module, int32, int32, int32) int32

//go:linkname Fn1850 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1850
func Fn1850(*base.Module, int32, int32, int32) int32

//go:linkname Fn1851 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn1851
func Fn1851(*base.Module, int32, int32) int32

//go:linkname Fn1853 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1853
func Fn1853(*base.Module, int32, int32, int32) int32

//go:linkname Fn1901 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn1901
func Fn1901(*base.Module, int32, int32, int32) int32

//go:linkname Fn1902 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn1902
func Fn1902(*base.Module, int32)

//go:linkname Fn1967 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn1967
func Fn1967(*base.Module, int32, int32) int32

//go:linkname Fn1970 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn1970
func Fn1970(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2375 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn2375
func Fn2375(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2379 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn2379
func Fn2379(*base.Module, int32, int32) int32

//go:linkname Fn2384 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2384
func Fn2384(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn2387 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn2387
func Fn2387(*base.Module, int32) int32

//go:linkname Fn2388 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn2388
func Fn2388(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2389 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn2389
func Fn2389(*base.Module, int32, int32, int32) int32

//go:linkname Fn2394 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn2394
func Fn2394(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2403 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn2403
func Fn2403(*base.Module, int32, int32)

//go:linkname Fn2415 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn2415
func Fn2415(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2416 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn2416
func Fn2416(*base.Module, int32, int32)

//go:linkname Fn2419 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2419
func Fn2419(*base.Module, int32, int32, int32) int32

//go:linkname Fn2420 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn2420
func Fn2420(*base.Module, int32, int32, int32, int32)

//go:linkname Fn2429 github.com/syumai/go-php/internal/internal/wasm2go/p13.Fn2429
func Fn2429(*base.Module, int32, int32, int32) int32

//go:linkname Fn2884 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2884
func Fn2884(*base.Module, int32, int32, int32) int32

//go:linkname Fn2894 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn2894
func Fn2894(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4095 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4095
func Fn4095(*base.Module, int32) int32

//go:linkname Fn4142 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4142
func Fn4142(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4337 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4337
func Fn4337(*base.Module, int32)

//go:linkname Fn4350 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn4350
func Fn4350(*base.Module, int32, int32) int32

//go:linkname Fn4360 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4360
func Fn4360(*base.Module, int32) float64

//go:linkname Fn4375 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4375
func Fn4375(*base.Module, int32) int32

//go:linkname Fn4426 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn4426
func Fn4426(*base.Module, int32, int32, int32) int32

//go:linkname Fn4428 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4428
func Fn4428(*base.Module, int32, int32) int32

//go:linkname Fn4429 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4429
func Fn4429(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4430 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4430
func Fn4430(*base.Module) int32

//go:linkname Fn4449 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn4449
func Fn4449(*base.Module, int32) int32

//go:linkname Fn4452 github.com/syumai/go-php/internal/internal/wasm2go/p3.Fn4452
func Fn4452(*base.Module, int32, int32, int32) int32

//go:linkname Fn4465 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4465
func Fn4465(*base.Module, int32, int32) int32

//go:linkname Fn4474 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn4474
func Fn4474(*base.Module, int32, int32, int32)

//go:linkname Fn4525 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4525
func Fn4525(*base.Module, int32, int32, int32) int32

//go:linkname Fn4526 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4526
func Fn4526(*base.Module, int32, int32, int32) int32

//go:linkname Fn4528 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4528
func Fn4528(*base.Module, int32, int32, int32) int32

//go:linkname Fn4547 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4547
func Fn4547(*base.Module, int32, int32, int32)

//go:linkname Fn4551 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4551
func Fn4551(*base.Module, int32, int32, int32)

//go:linkname Fn4555 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4555
func Fn4555(*base.Module, int32, int32)

//go:linkname Fn4587 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4587
func Fn4587(*base.Module) int32

//go:linkname Fn4595 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4595
func Fn4595(*base.Module) int32

//go:linkname Fn4609 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4609
func Fn4609(*base.Module, int32) int32

//go:linkname Fn4610 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4610
func Fn4610(*base.Module, int32)

//go:linkname Fn4611 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn4611
func Fn4611(*base.Module, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4614
func Fn4614(*base.Module, int32) int32

//go:linkname Fn4620 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4620
func Fn4620(*base.Module, int32, int32) int32

//go:linkname Fn4634 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4634
func Fn4634(*base.Module, int32, int32)

//go:linkname Fn4637 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4637
func Fn4637(*base.Module, int32, int32, int32)

//go:linkname Fn4991 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4991
func Fn4991(*base.Module, int32, int32, int32) int32

//go:linkname Fn4997 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4997
func Fn4997(*base.Module, int32, int32)

//go:linkname Fn5906 github.com/syumai/go-php/internal/internal/wasm2go/p10.Fn5906
func Fn5906(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6049 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6049
func Fn6049(*base.Module, int32) int32

//go:linkname Fn6127 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6127
func Fn6127(*base.Module, int32, int32, int32) int32

//go:linkname Fn6128 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6128
func Fn6128(*base.Module, int32, int32, int32) int32

//go:linkname Fn6129 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6129
func Fn6129(*base.Module, int32, int32)

//go:linkname Fn6131 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6131
func Fn6131(*base.Module, int32, int32, int32) int32

//go:linkname Fn6132 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6132
func Fn6132(*base.Module, int32, int32, int32) int32

//go:linkname Fn6135 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6135
func Fn6135(*base.Module, int32, int32) int32

//go:linkname Fn6136 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn6136
func Fn6136(*base.Module, int32, int32) int32

//go:linkname Fn6139 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn6139
func Fn6139(*base.Module, int32, int32) int32

//go:linkname Fn6144 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn6144
func Fn6144(*base.Module, int32) int32

//go:linkname Fn6147 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn6147
func Fn6147(*base.Module, int32, int32, int32) int32

//go:linkname Fn6152 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn6152
func Fn6152(*base.Module, int32, int32) int32

//go:linkname Fn6155 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn6155
func Fn6155(*base.Module, int32) int32

//go:linkname Fn6156 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn6156
func Fn6156(*base.Module, int32)
