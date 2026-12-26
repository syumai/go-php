//go:build !arm64 && !amd64

package p4

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn86 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn86
func Fn86(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn243 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn243
func Fn243(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn254 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn254
func Fn254(*base.Module, int32, int32, int32)

//go:linkname Fn259 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn259
func Fn259(*base.Module, int32, int32, int32) int32

//go:linkname Fn261 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn261
func Fn261(*base.Module, int32, int32, int32)

//go:linkname Fn309 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn309
func Fn309(*base.Module, int32, int32, int32)

//go:linkname Fn317 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn317
func Fn317(*base.Module, int32, int32) int32

//go:linkname Fn334 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn334
func Fn334(*base.Module, int32)

//go:linkname Fn337 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn337
func Fn337(*base.Module, int32)

//go:linkname Fn338 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn338
func Fn338(*base.Module, int32, int32) int32

//go:linkname Fn339 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn339
func Fn339(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn347 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn347
func Fn347(*base.Module, int32, int32, int32)

//go:linkname Fn349 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn349
func Fn349(*base.Module, int32, int32, int32) int32

//go:linkname Fn351 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn351
func Fn351(*base.Module, int32, int32)

//go:linkname Fn356 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn356
func Fn356(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn357 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn357
func Fn357(*base.Module, int32) int32

//go:linkname Fn358 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn358
func Fn358(*base.Module, int32, int32)

//go:linkname Fn360 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn360
func Fn360(*base.Module, int32, int32)

//go:linkname Fn363 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn363
func Fn363(*base.Module, int32)

//go:linkname Fn364 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn364
func Fn364(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn367 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn367
func Fn367(*base.Module, int32)

//go:linkname Fn369 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn369
func Fn369(*base.Module, int32)

//go:linkname Fn371 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn371
func Fn371(*base.Module, int32)

//go:linkname Fn372 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn372
func Fn372(*base.Module, int32) int32

//go:linkname Fn373 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn373
func Fn373(*base.Module, int32, int32, int32) int32

//go:linkname Fn374 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn374
func Fn374(*base.Module, int32, int32)

//go:linkname Fn375 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn375
func Fn375(*base.Module, int32)

//go:linkname Fn391 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn391
func Fn391(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn393 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn393
func Fn393(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn396 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn396
func Fn396(*base.Module, int32, int32, float64, int32)

//go:linkname Fn479 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn479
func Fn479(*base.Module, int32, int32, int32, int32)

//go:linkname Fn507 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn507
func Fn507(*base.Module, int32, int32)

//go:linkname Fn508 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn508
func Fn508(*base.Module, int32, int32)

//go:linkname Fn516 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn516
func Fn516(*base.Module, int32, int32)

//go:linkname Fn562 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn562
func Fn562(*base.Module, int32) int32

//go:linkname Fn593 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn593
func Fn593(*base.Module, int32, int32, int32, int32)

//go:linkname Fn594 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn594
func Fn594(*base.Module, int32, int32, int32)

//go:linkname Fn595 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn595
func Fn595(*base.Module, int32, int32, int32)

//go:linkname Fn596 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn596
func Fn596(*base.Module, int32, int32, int32)

//go:linkname Fn597 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn597
func Fn597(*base.Module, int32, int32)

//go:linkname Fn598 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn598
func Fn598(*base.Module, int32, int32, int32)

//go:linkname Fn599 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn599
func Fn599(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn600 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn600
func Fn600(*base.Module, int32, int32, int32, int32)

//go:linkname Fn601 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn601
func Fn601(*base.Module, int32, int32, int32, int32)

//go:linkname Fn602 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn602
func Fn602(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn603 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn603
func Fn603(*base.Module, int32, int32, int32, int32)

//go:linkname Fn604 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn604
func Fn604(*base.Module, int32, int32, int32)

//go:linkname Fn605 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn605
func Fn605(*base.Module, int32, int32, int32)

//go:linkname Fn606 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn606
func Fn606(*base.Module, int32, int32, int32)

//go:linkname Fn607 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn607
func Fn607(*base.Module, int32, int32, int32)

//go:linkname Fn609 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn609
func Fn609(*base.Module, int32, int32, int32)

//go:linkname Fn611 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn611
func Fn611(*base.Module, int32, int32, int32, int32)

//go:linkname Fn741 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn741
func Fn741(*base.Module, int32, int32, int32) int32

//go:linkname Fn743 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn743
func Fn743(*base.Module, int32, int32, int32)

//go:linkname Fn744 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn744
func Fn744(*base.Module, int32) int32

//go:linkname Fn751 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn751
func Fn751(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn762 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn762
func Fn762(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1021 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1021
func Fn1021(*base.Module, int32, int32) int32

//go:linkname Fn1777 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn1777
func Fn1777(*base.Module, int32, int32, int32) int32

//go:linkname Fn3052 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn3052
func Fn3052(*base.Module, int32, int32)

//go:linkname Fn3091 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn3091
func Fn3091(*base.Module, int32) int32

//go:linkname Fn3092 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn3092
func Fn3092(*base.Module) int32

//go:linkname Fn3099 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn3099
func Fn3099(*base.Module) int32

//go:linkname Fn3100 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn3100
func Fn3100(*base.Module) int32

//go:linkname Fn3103 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn3103
func Fn3103(*base.Module, int32, int32) int32

//go:linkname Fn3112 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn3112
func Fn3112(*base.Module, int32) int32

//go:linkname Fn3121 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn3121
func Fn3121(*base.Module, int32, int32, int32) int32

//go:linkname Fn3149 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn3149
func Fn3149(*base.Module, int32, int32, int32) int32

//go:linkname Fn4346 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4346
func Fn4346(*base.Module, int32, int32, int32) int32

//go:linkname Fn4347 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4347
func Fn4347(*base.Module, int32, int32, int32) int32

//go:linkname Fn4348 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4348
func Fn4348(*base.Module, int32, int32, int32) int32

//go:linkname Fn4356 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4356
func Fn4356(*base.Module)

//go:linkname Fn4360 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn4360
func Fn4360(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4365 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4365
func Fn4365(*base.Module, int32, int32, int32)

//go:linkname Fn4367 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4367
func Fn4367(*base.Module, int32, int32, int32)

//go:linkname Fn4369 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4369
func Fn4369(*base.Module)

//go:linkname Fn4370 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn4370
func Fn4370(*base.Module)

//go:linkname Fn4371 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4371
func Fn4371(*base.Module, int32, int32, int32)

//go:linkname Fn4386 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn4386
func Fn4386(*base.Module, int32) int32

//go:linkname Fn4403 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4403
func Fn4403(*base.Module, int32, int32) int32

//go:linkname Fn4404 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4404
func Fn4404(*base.Module, int32, int32) int32

//go:linkname Fn4405 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn4405
func Fn4405(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4436 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4436
func Fn4436(*base.Module, int32, int32, int32) int32

//go:linkname Fn4437 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn4437
func Fn4437(*base.Module, int32, int32, int32) int32

//go:linkname Fn4449 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4449
func Fn4449(*base.Module, int32, int32) int32

//go:linkname Fn4451 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn4451
func Fn4451(*base.Module, int32, int32) int32

//go:linkname Fn4459 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn4459
func Fn4459(*base.Module, int32, int32) int32

//go:linkname Fn4462 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4462
func Fn4462(*base.Module, int32, int32) int32

//go:linkname Fn4463 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4463
func Fn4463(*base.Module, int32)

//go:linkname Fn4546 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn4546
func Fn4546(*base.Module, int32)

//go:linkname Fn4547 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4547
func Fn4547(*base.Module, int32)

//go:linkname Fn4551 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4551
func Fn4551(*base.Module, int32)

//go:linkname Fn4594 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4594
func Fn4594(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4607 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4607
func Fn4607(*base.Module, int32, int32) int32

//go:linkname Fn4626 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4626
func Fn4626(*base.Module, int32, int32) int32

//go:linkname Fn4665 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4665
func Fn4665(*base.Module, int32) int32

//go:linkname Fn4825 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4825
func Fn4825(*base.Module, int32) int32

//go:linkname Fn4827 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4827
func Fn4827(*base.Module, int32)

//go:linkname Fn4853 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4853
func Fn4853(*base.Module) int32

//go:linkname Fn4864 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4864
func Fn4864(*base.Module) int32

//go:linkname Fn4870 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4870
func Fn4870(*base.Module, int32)

//go:linkname Fn4873 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4873
func Fn4873(*base.Module, int32) int32

//go:linkname Fn4874 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn4874
func Fn4874(*base.Module, int32, int32) int32

//go:linkname Fn4876 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4876
func Fn4876(*base.Module, int32, int32, int32) int32

//go:linkname Fn4877 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4877
func Fn4877(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4879 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4879
func Fn4879(*base.Module, int32, int32) int32

//go:linkname Fn4880 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4880
func Fn4880(*base.Module, int32, int32) int32

//go:linkname Fn4881 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4881
func Fn4881(*base.Module, int32) int32

//go:linkname Fn4882 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4882
func Fn4882(*base.Module, int32, int32) int32

//go:linkname Fn4884 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4884
func Fn4884(*base.Module, int32) int32

//go:linkname Fn4886 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4886
func Fn4886(*base.Module, int32, int32, int32) int32

//go:linkname Fn4889 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4889
func Fn4889(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4905 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4905
func Fn4905(*base.Module, int32, int32, int32) int32

//go:linkname Fn6231 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn6231
func Fn6231(*base.Module, int32, int32)

//go:linkname Fn6404 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn6404
func Fn6404(*base.Module, int32, int32, int32) int32

//go:linkname Fn6405 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn6405
func Fn6405(*base.Module, int32, int32, int32) int32

//go:linkname Fn6409 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn6409
func Fn6409(*base.Module, int32, int32) int32

//go:linkname Fn6417 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn6417
func Fn6417(*base.Module, int32) int32

//go:linkname Fn6428 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn6428
func Fn6428(*base.Module, int32) int32

//go:linkname Fn6429 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn6429
func Fn6429(*base.Module, int32)
