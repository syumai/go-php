//go:build !arm64 && !amd64

package p3

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn711 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn711
func Fn711(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1168 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn1168
func Fn1168(*base.Module, int32, int32)

//go:linkname Fn14547 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn14547
func Fn14547(*base.Module, int32, int32) int32

//go:linkname Fn14548 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn14548
func Fn14548(*base.Module, int32, int32) int32

//go:linkname Fn14552 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn14552
func Fn14552(*base.Module, int32, int32)

//go:linkname Fn14590 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn14590
func Fn14590(*base.Module, int32, int32, int32, int32)

//go:linkname Fn14599 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn14599
func Fn14599(*base.Module, int32)

//go:linkname Fn16233 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16233
func Fn16233(*base.Module, int32, int32, int32)

//go:linkname Fn16234 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn16234
func Fn16234(*base.Module, int32, int32)

//go:linkname Fn16235 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16235
func Fn16235(*base.Module, int32, int32)

//go:linkname Fn16238 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16238
func Fn16238(*base.Module, int32, int32)

//go:linkname Fn16243 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16243
func Fn16243(*base.Module) int32

//go:linkname Fn16244 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn16244
func Fn16244(*base.Module, int64) int32

//go:linkname Fn16245 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16245
func Fn16245(*base.Module, int32)

//go:linkname Fn16246 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn16246
func Fn16246(*base.Module, int32, int64) int32

//go:linkname Fn16249 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn16249
func Fn16249(*base.Module, int32) int64

//go:linkname Fn16250 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16250
func Fn16250(*base.Module, int32) float64

//go:linkname Fn16251 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16251
func Fn16251(*base.Module, int32, int32) int32

//go:linkname Fn16254 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn16254
func Fn16254(*base.Module, int32)

//go:linkname Fn16258 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16258
func Fn16258(*base.Module, int32, int64) int32

//go:linkname Fn16259 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16259
func Fn16259(*base.Module, int32, int32, int64) int32

//go:linkname Fn16260 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn16260
func Fn16260(*base.Module, int32, int32)

//go:linkname Fn16261 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16261
func Fn16261(*base.Module, int32) int32

//go:linkname Fn16264 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16264
func Fn16264(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16265 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn16265
func Fn16265(*base.Module, int32, int32)

//go:linkname Fn16288 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn16288
func Fn16288(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16289 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn16289
func Fn16289(*base.Module, int32)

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

//go:linkname Fn16303 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16303
func Fn16303(*base.Module, int32, int32)

//go:linkname Fn16307 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn16307
func Fn16307(*base.Module, int32)

//go:linkname Fn16308 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn16308
func Fn16308(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16311 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16311
func Fn16311(*base.Module, int32)

//go:linkname Fn16312 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn16312
func Fn16312(*base.Module, int32) int32

//go:linkname Fn16313 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn16313
func Fn16313(*base.Module, int32)

//go:linkname Fn16314 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn16314
func Fn16314(*base.Module, int32, int32, int32) int32

//go:linkname Fn16315 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn16315
func Fn16315(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16316 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16316
func Fn16316(*base.Module, int32, int32) int32

//go:linkname Fn16317 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn16317
func Fn16317(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16318 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn16318
func Fn16318(*base.Module, int32) int32

//go:linkname Fn16319 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn16319
func Fn16319(*base.Module, int32, int32, int32) int32

//go:linkname Fn16320 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn16320
func Fn16320(*base.Module, int32)

//go:linkname Fn16321 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn16321
func Fn16321(*base.Module, int32) int32

//go:linkname Fn16322 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn16322
func Fn16322(*base.Module, int32) int32

//go:linkname Fn16323 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn16323
func Fn16323(*base.Module, int32) int32

//go:linkname Fn16324 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn16324
func Fn16324(*base.Module, int32, int32, int32) int32

//go:linkname Fn16325 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16325
func Fn16325(*base.Module, int32, int32) int32

//go:linkname Fn16326 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16326
func Fn16326(*base.Module, int32, int32) int32

//go:linkname Fn16327 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn16327
func Fn16327(*base.Module, int32, int32) int32

//go:linkname Fn16328 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn16328
func Fn16328(*base.Module, int32)

//go:linkname Fn16329 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16329
func Fn16329(*base.Module, int32)

//go:linkname Fn16331 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16331
func Fn16331(*base.Module, int32) int32

//go:linkname Fn16340 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn16340
func Fn16340(*base.Module, int32, int32, int32) int32

//go:linkname Fn16341 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn16341
func Fn16341(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16343 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn16343
func Fn16343(*base.Module, int32, int32, int32)

//go:linkname Fn16344 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn16344
func Fn16344(*base.Module, int32, int32, int32) int32

//go:linkname Fn16346 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn16346
func Fn16346(*base.Module, int32, int32)

//go:linkname Fn16347 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16347
func Fn16347(*base.Module, int32)

//go:linkname Fn16348 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn16348
func Fn16348(*base.Module, int32)

//go:linkname Fn16352 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn16352
func Fn16352(*base.Module, int32) int32

//go:linkname Fn16353 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16353
func Fn16353(*base.Module, int32)

//go:linkname Fn16355 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn16355
func Fn16355(*base.Module, int32) int32

//go:linkname Fn16356 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn16356
func Fn16356(*base.Module, int32) int32

//go:linkname Fn16360 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn16360
func Fn16360(*base.Module, int32) int32

//go:linkname Fn16365 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16365
func Fn16365(*base.Module, int32, int32) int32

//go:linkname Fn16371 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn16371
func Fn16371(*base.Module, int32, int32) int32

//go:linkname Fn16373 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn16373
func Fn16373(*base.Module, int32) int32

//go:linkname Fn16374 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn16374
func Fn16374(*base.Module, int32, int32) int32

//go:linkname Fn16375 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16375
func Fn16375(*base.Module, int32)

//go:linkname Fn16376 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn16376
func Fn16376(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16389 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn16389
func Fn16389(*base.Module, int32, int32)

//go:linkname Fn16391 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn16391
func Fn16391(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16394 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn16394
func Fn16394(*base.Module, int32, int32, int32) int32

//go:linkname Fn16403 github.com/syumai/go-php/internal/internal/wasm2go/p42.Fn16403
func Fn16403(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16404 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn16404
func Fn16404(*base.Module, int32, int32, int32) int32

//go:linkname Fn16406 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn16406
func Fn16406(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16407 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn16407
func Fn16407(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16409 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16409
func Fn16409(*base.Module, int32, int64) int32

//go:linkname Fn16419 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn16419
func Fn16419(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16424 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn16424
func Fn16424(*base.Module, int32, int32, int32)

//go:linkname Fn16443 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn16443
func Fn16443(*base.Module, int32, int32, int32) int32

//go:linkname Fn16457 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn16457
func Fn16457(*base.Module, int32, int32, int32) int32

//go:linkname Fn16458 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn16458
func Fn16458(*base.Module, int32, int32)

//go:linkname Fn16464 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn16464
func Fn16464(*base.Module, int32, int32)

//go:linkname Fn16502 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn16502
func Fn16502(*base.Module, int32) int32

//go:linkname Fn16507 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn16507
func Fn16507(*base.Module, int32)

//go:linkname Fn16508 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn16508
func Fn16508(*base.Module, int32, int32, int32) int32

//go:linkname Fn16529 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn16529
func Fn16529(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16530 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn16530
func Fn16530(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16531 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn16531
func Fn16531(*base.Module, int32)

//go:linkname Fn16532 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn16532
func Fn16532(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16539 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn16539
func Fn16539(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16542 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16542
func Fn16542(*base.Module, int32)

//go:linkname Fn16545 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn16545
func Fn16545(*base.Module, int32) int32

//go:linkname Fn16546 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn16546
func Fn16546(*base.Module, int32, int32)

//go:linkname Fn16547 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn16547
func Fn16547(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16548 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn16548
func Fn16548(*base.Module, int32) int32

//go:linkname Fn16549 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn16549
func Fn16549(*base.Module, int32, int32) int32

//go:linkname Fn16550 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn16550
func Fn16550(*base.Module, int32, int32)

//go:linkname Fn16552 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn16552
func Fn16552(*base.Module, int32, int32)

//go:linkname Fn16553 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn16553
func Fn16553(*base.Module, int32)

//go:linkname Fn16555 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn16555
func Fn16555(*base.Module, int32, int32, int32) int32

//go:linkname Fn16556 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16556
func Fn16556(*base.Module, int32, int32, int32) int32

//go:linkname Fn16557 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn16557
func Fn16557(*base.Module, int32, int32) int32

//go:linkname Fn16560 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn16560
func Fn16560(*base.Module, int32, int32, int32) int32

//go:linkname Fn16562 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn16562
func Fn16562(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16563 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn16563
func Fn16563(*base.Module, int32)

//go:linkname Fn16564 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16564
func Fn16564(*base.Module, int32, int32, int32)

//go:linkname Fn16565 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn16565
func Fn16565(*base.Module, int32) int32

//go:linkname Fn16566 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn16566
func Fn16566(*base.Module, int32, int32, int32)

//go:linkname Fn16567 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn16567
func Fn16567(*base.Module, int32, int32, int32) int32

//go:linkname Fn16568 github.com/syumai/go-php/internal/internal/wasm2go/p66.Fn16568
func Fn16568(*base.Module, int32, int32, int32) int32

//go:linkname Fn16569 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn16569
func Fn16569(*base.Module, int32) int32

//go:linkname Fn16570 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16570
func Fn16570(*base.Module, int32) int32

//go:linkname Fn16572 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn16572
func Fn16572(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16574 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn16574
func Fn16574(*base.Module, int32) int32

//go:linkname Fn16575 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn16575
func Fn16575(*base.Module, int32, int64)

//go:linkname Fn16576 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn16576
func Fn16576(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16577 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn16577
func Fn16577(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16578 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn16578
func Fn16578(*base.Module, int32, int32, int32)

//go:linkname Fn16579 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn16579
func Fn16579(*base.Module, int32, int32, int32, int64) int32

//go:linkname Fn16580 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16580
func Fn16580(*base.Module, int32, int32)

//go:linkname Fn16581 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn16581
func Fn16581(*base.Module, int32, int32)

//go:linkname Fn16582 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn16582
func Fn16582(*base.Module, int32, int32) int32

//go:linkname Fn16584 github.com/syumai/go-php/internal/internal/wasm2go/p49.Fn16584
func Fn16584(*base.Module, int32, int32, int32) int32

//go:linkname Fn16585 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn16585
func Fn16585(*base.Module, int32, int32, int32) int32

//go:linkname Fn16586 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn16586
func Fn16586(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16587 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn16587
func Fn16587(*base.Module, int32, int32, int32) int32

//go:linkname Fn16588 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn16588
func Fn16588(*base.Module, int32, int32) int32

//go:linkname Fn16589 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn16589
func Fn16589(*base.Module, int32) int32

//go:linkname Fn16590 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn16590
func Fn16590(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16591 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn16591
func Fn16591(*base.Module, int32) int32

//go:linkname Fn16592 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn16592
func Fn16592(*base.Module, int32, int32) int32

//go:linkname Fn16593 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn16593
func Fn16593(*base.Module, int32) int32

//go:linkname Fn16594 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn16594
func Fn16594(*base.Module, int32, int32) int32

//go:linkname Fn16595 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn16595
func Fn16595(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16596 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn16596
func Fn16596(*base.Module, int32, int32, int32) int32

//go:linkname Fn16597 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn16597
func Fn16597(*base.Module, int32, int32) int32

//go:linkname Fn16599 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn16599
func Fn16599(*base.Module, int32, int32) int32

//go:linkname Fn16600 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn16600
func Fn16600(*base.Module, int32, int32, int32)

//go:linkname Fn16603 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn16603
func Fn16603(*base.Module, int32, int64, int32, int32) int32

//go:linkname Fn16604 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn16604
func Fn16604(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16605 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn16605
func Fn16605(*base.Module, int32) int32

//go:linkname Fn16607 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn16607
func Fn16607(*base.Module, int32) int64

//go:linkname Fn16608 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn16608
func Fn16608(*base.Module, int32, int32) int32

//go:linkname Fn16609 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16609
func Fn16609(*base.Module, int32, int32)

//go:linkname Fn16626 github.com/syumai/go-php/internal/internal/wasm2go/p46.Fn16626
func Fn16626(*base.Module, int32, int32, int32) int32

//go:linkname Fn16627 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn16627
func Fn16627(*base.Module, int32, int32, int32)

//go:linkname Fn16633 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16633
func Fn16633(*base.Module, int32, int32) int32

//go:linkname Fn16634 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn16634
func Fn16634(*base.Module, int32, int32, int32)

//go:linkname Fn16635 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16635
func Fn16635(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16636 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn16636
func Fn16636(*base.Module, int32, int32, int32) int32

//go:linkname Fn16638 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn16638
func Fn16638(*base.Module, int32) int32

//go:linkname Fn18578 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn18578
func Fn18578(*base.Module, int32, int32) int32

//go:linkname Fn18585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18585
func Fn18585(*base.Module, int32) int32

//go:linkname Fn18592 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18592
func Fn18592(*base.Module, int32, int32) int32
