//go:build !arm64 && !amd64

package p11

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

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

//go:linkname Fn4506 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn4506
func Fn4506(*base.Module, int32, int32, int32) int32

//go:linkname Fn4934 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4934
func Fn4934(*base.Module, int32) int32

//go:linkname Fn5028 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5028
func Fn5028(*base.Module, int32) int32

//go:linkname Fn5031 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5031
func Fn5031(*base.Module, int32, int32) int32

//go:linkname Fn5042 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5042
func Fn5042(*base.Module, int32, int32) int32

//go:linkname Fn5113 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5113
func Fn5113(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5118 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn5118
func Fn5118(*base.Module, int32, int32) int32

//go:linkname Fn5490 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn5490
func Fn5490(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5522 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn5522
func Fn5522(*base.Module, int32, int32)

//go:linkname Fn5525 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5525
func Fn5525(*base.Module, int32)

//go:linkname Fn5527 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn5527
func Fn5527(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5529 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn5529
func Fn5529(*base.Module, int32)

//go:linkname Fn5531 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn5531
func Fn5531(*base.Module, int32, int32)

//go:linkname Fn5532 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn5532
func Fn5532(*base.Module, int32, int32)

//go:linkname Fn5533 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5533
func Fn5533(*base.Module, int32, int32) float64

//go:linkname Fn5538 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn5538
func Fn5538(*base.Module, int32, int32, int32) int32

//go:linkname Fn5539 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5539
func Fn5539(*base.Module, int32, int32) int32

//go:linkname Fn5540 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn5540
func Fn5540(*base.Module, int32, int32) int32

//go:linkname Fn5542 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5542
func Fn5542(*base.Module, int32) int32

//go:linkname Fn5544 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5544
func Fn5544(*base.Module, int32, int32, int32) int32

//go:linkname Fn5546 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5546
func Fn5546(*base.Module, int32) int32

//go:linkname Fn5553 github.com/syumai/go-php/internal/internal/wasm2go/p50.Fn5553
func Fn5553(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5554 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5554
func Fn5554(*base.Module, int32, int32, float64, int32) int32

//go:linkname Fn5555 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn5555
func Fn5555(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5556 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn5556
func Fn5556(*base.Module, int32, int32, int32) int32

//go:linkname Fn5559 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn5559
func Fn5559(*base.Module, int32, int32)

//go:linkname Fn5560 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn5560
func Fn5560(*base.Module, int32, int32, int32) int32

//go:linkname Fn5563 github.com/syumai/go-php/internal/internal/wasm2go/p65.Fn5563
func Fn5563(*base.Module, int32, int32) int32

//go:linkname Fn5564 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn5564
func Fn5564(*base.Module, int32, int32)

//go:linkname Fn5577 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5577
func Fn5577(*base.Module, int32)

//go:linkname Fn5578 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn5578
func Fn5578(*base.Module, int32, int32) int32

//go:linkname Fn5591 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5591
func Fn5591(*base.Module, int32, int32) int32

//go:linkname Fn5598 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5598
func Fn5598(*base.Module, int32, int32) int32

//go:linkname Fn5631 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5631
func Fn5631(*base.Module, int32)

//go:linkname Fn5825 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn5825
func Fn5825(*base.Module, int32, int32, int32) int32

//go:linkname Fn5826 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5826
func Fn5826(*base.Module, int32, int32, int32)

//go:linkname Fn5828 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5828
func Fn5828(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5829 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn5829
func Fn5829(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5835 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5835
func Fn5835(*base.Module, int32, int32, int32) int32

//go:linkname Fn5837 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn5837
func Fn5837(*base.Module, int32, int32, int32) int32

//go:linkname Fn5845 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5845
func Fn5845(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5854 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5854
func Fn5854(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5870 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn5870
func Fn5870(*base.Module, int32, int32) int32

//go:linkname Fn5880 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn5880
func Fn5880(*base.Module, int32, int32) int32

//go:linkname Fn5881 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5882 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5882
func Fn5882(*base.Module, int32, int32) int32

//go:linkname Fn5887 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn5887
func Fn5887(*base.Module, int32) int32

//go:linkname Fn5928 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5928
func Fn5928(*base.Module, int32)

//go:linkname Fn5931 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn5931
func Fn5931(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5944 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn5944
func Fn5944(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5948 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn5948
func Fn5948(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5953 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn5953
func Fn5953(*base.Module, int32) int32

//go:linkname Fn5957 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn5957
func Fn5957(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5960 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5960
func Fn5960(*base.Module, int32) int32

//go:linkname Fn5965 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5965
func Fn5965(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5966
func Fn5966(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6007 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn6007
func Fn6007(*base.Module, int32, int32) int32

//go:linkname Fn17663 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn17663
func Fn17663(*base.Module, int32, int32) int32

//go:linkname Fn17681 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn17681
func Fn17681(*base.Module, int32) int32

//go:linkname Fn17682 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn17682
func Fn17682(*base.Module, int32)
