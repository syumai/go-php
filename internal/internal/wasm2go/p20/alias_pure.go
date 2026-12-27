//go:build !arm64 && !amd64

package p20

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn579 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn583 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn583
func Fn583(*base.Module, int32, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn584
func Fn584(*base.Module, int32, int32, int32) int32

//go:linkname Fn592 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn592
func Fn592(*base.Module, int32, int32) int32

//go:linkname Fn668 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn668
func Fn668(*base.Module, int32) int32

//go:linkname Fn672 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn672
func Fn672(*base.Module, int32, int32)

//go:linkname Fn673 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn673
func Fn673(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn680 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn680
func Fn680(*base.Module, int32, int32, int32)

//go:linkname Fn690 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn690
func Fn690(*base.Module, int32, int32) int32

//go:linkname Fn697 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn697
func Fn697(*base.Module, int32, int32, int32) int32

//go:linkname Fn1034 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn1034
func Fn1034(*base.Module, int32, int32) int64

//go:linkname Fn2373 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn2373
func Fn2373(*base.Module, int32, int32) int32

//go:linkname Fn2374 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn2374
func Fn2374(*base.Module, int32) int32

//go:linkname Fn2399 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn2399
func Fn2399(*base.Module, int32) int32

//go:linkname Fn2400 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn2400
func Fn2400(*base.Module, int32) int32

//go:linkname Fn2605 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn2605
func Fn2605(*base.Module, int32, int32)

//go:linkname Fn4455 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn4455
func Fn4455(*base.Module, int32, int32) int32

//go:linkname Fn4499 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4499
func Fn4499(*base.Module, int32, int32, int32)

//go:linkname Fn4501 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4501
func Fn4501(*base.Module, int32, int32, int32)

//go:linkname Fn4520 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4520
func Fn4520(*base.Module, int32) int32

//go:linkname Fn4539 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4539
func Fn4539(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4571 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn4571
func Fn4571(*base.Module, int32, int32, int32) int32

//go:linkname Fn4583 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn4583
func Fn4583(*base.Module, int32, int32, int32) int32

//go:linkname Fn4598 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn4598
func Fn4598(*base.Module, int32)

//go:linkname Fn4681 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4681
func Fn4681(*base.Module, int32)

//go:linkname Fn4682 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4682
func Fn4682(*base.Module, int32)

//go:linkname Fn4700 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4700
func Fn4700(*base.Module, int32)

//go:linkname Fn4721 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4721
func Fn4721(*base.Module, int32) int32

//go:linkname Fn4730 github.com/syumai/go-php/internal/internal/wasm2go/p44.Fn4730
func Fn4730(*base.Module, int32, int32, int32) int32

//go:linkname Fn4731 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4731
func Fn4731(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4750 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4750
func Fn4750(*base.Module, int32, int32, int32) int32

//go:linkname Fn4751 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4751
func Fn4751(*base.Module, int32, int32, int32) int32

//go:linkname Fn4812 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4812
func Fn4812(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4813 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4813
func Fn4813(*base.Module) int32

//go:linkname Fn4814 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4814
func Fn4814(*base.Module, int32) int32

//go:linkname Fn4821 github.com/syumai/go-php/internal/internal/wasm2go/p37.Fn4821
func Fn4821(*base.Module, int32)

//go:linkname Fn4823 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4823
func Fn4823(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4824 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn4824
func Fn4824(*base.Module, int32, int32, int32) int32

//go:linkname Fn4825 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4825
func Fn4825(*base.Module, int32, int32, int32) int32

//go:linkname Fn4826 github.com/syumai/go-php/internal/internal/wasm2go/p56.Fn4826
func Fn4826(*base.Module, int32, int32) int32

//go:linkname Fn4827 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4827
func Fn4827(*base.Module, int32, int32) int32

//go:linkname Fn4832 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4832
func Fn4832(*base.Module, int32, int32) int32

//go:linkname Fn4836 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn4836
func Fn4836(*base.Module, int32, int32, int32) int32

//go:linkname Fn4838 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4838
func Fn4838(*base.Module, int32, int32, int32)

//go:linkname Fn4852 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn4852
func Fn4852(*base.Module, int32, int32, int32) int32

//go:linkname Fn4857 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn4857
func Fn4857(*base.Module, int32)

//go:linkname Fn4859 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4859
func Fn4859(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4860 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4860
func Fn4860(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4861 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn4861
func Fn4861(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4862 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4862
func Fn4862(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4864 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4864
func Fn4864(*base.Module, int32)

//go:linkname Fn4865 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn4865
func Fn4865(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4867 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn4867
func Fn4867(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4869 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4869
func Fn4869(*base.Module, int32) int32

//go:linkname Fn4870 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4870
func Fn4870(*base.Module, int32) int32

//go:linkname Fn4874 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4874
func Fn4874(*base.Module, int32) int32

//go:linkname Fn4876 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn4876
func Fn4876(*base.Module, int32, int32, int32) int32

//go:linkname Fn4879 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn4879
func Fn4879(*base.Module, int32)

//go:linkname Fn4885 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn4885
func Fn4885(*base.Module, int32, int32)

//go:linkname Fn4886 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn4886
func Fn4886(*base.Module, int32, int32, int32)

//go:linkname Fn4887 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn4887
func Fn4887(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4890 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4898 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4898
func Fn4898(*base.Module, int32) int32

//go:linkname Fn4905 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4905
func Fn4905(*base.Module)

//go:linkname Fn4918 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4918
func Fn4918(*base.Module, int32, int32, int32)

//go:linkname Fn4919 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4919
func Fn4919(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4920 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4920
func Fn4920(*base.Module, int32) int32

//go:linkname Fn4921 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4921
func Fn4921(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4922 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn4922
func Fn4922(*base.Module, int32, int32, int32)

//go:linkname Fn4923 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn4923
func Fn4923(*base.Module, int32, int32, int32) int32

//go:linkname Fn4924 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn4924
func Fn4924(*base.Module, int32) int32

//go:linkname Fn4928 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn4928
func Fn4928(*base.Module, int32, int32, int32)

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4930
func Fn4930(*base.Module, int32) int32

//go:linkname Fn4932 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4932
func Fn4932(*base.Module, int32, int32, int32)

//go:linkname Fn4933 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4933
func Fn4933(*base.Module, int32, int32, int32)

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn4936
func Fn4936(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4937 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn4937
func Fn4937(*base.Module, int32, int32)

//go:linkname Fn4938 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn4938
func Fn4938(*base.Module, int32, int32, int32)

//go:linkname Fn4944 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn4944
func Fn4944(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4954 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4954
func Fn4954(*base.Module)

//go:linkname Fn4955 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4955
func Fn4955(*base.Module)

//go:linkname Fn4957 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4957
func Fn4957(*base.Module, int32, int32, int32) int32

//go:linkname Fn4960 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4960
func Fn4960(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4964 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn4964
func Fn4964(*base.Module, int32) int32

//go:linkname Fn4966 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4966
func Fn4966(*base.Module, int32)

//go:linkname Fn4990 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4990
func Fn4990(*base.Module) int32

//go:linkname Fn4992 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4992
func Fn4992(*base.Module) int32

//go:linkname Fn5011 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5011
func Fn5011(*base.Module, int32)

//go:linkname Fn5014 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5014
func Fn5014(*base.Module, int32) int32

//go:linkname Fn5017 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5017
func Fn5017(*base.Module, int32, int32, int32) int32

//go:linkname Fn5019 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5019
func Fn5019(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5058 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn5058
func Fn5058(*base.Module, int32) int32

//go:linkname Fn5072 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5072
func Fn5072(*base.Module, int32, int32) int32

//go:linkname Fn5084 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5084
func Fn5084(*base.Module, int32, int32, int32) int32

//go:linkname Fn5085 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5085
func Fn5085(*base.Module, int32)

//go:linkname Fn5086 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn5086
func Fn5086(*base.Module, int32, int32, int32) int32

//go:linkname Fn5090 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn5090
func Fn5090(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5143 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5143
func Fn5143(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5206 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5206
func Fn5206(*base.Module, int32, int32) int32

//go:linkname Fn5477 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5477
func Fn5477(*base.Module, int32) int32

//go:linkname Fn5493 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5493
func Fn5493(*base.Module, int32, int32) int32

//go:linkname Fn5507 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn5507
func Fn5507(*base.Module, int32, int32) int32

//go:linkname Fn5520 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5520
func Fn5520(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5542 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn5542
func Fn5542(*base.Module, int32, int32, int32) int32

//go:linkname Fn5723 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5723
func Fn5723(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5735 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn5735
func Fn5735(*base.Module, int32, int32)

//go:linkname Fn5737 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn5737
func Fn5737(*base.Module, int32, int32)

//go:linkname Fn5742 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn5742
func Fn5742(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5745 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5745
func Fn5745(*base.Module, int32)

//go:linkname Fn5748 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn5748
func Fn5748(*base.Module, int32, int32) int32

//go:linkname Fn5750 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5750
func Fn5750(*base.Module, int32, int32) int32

//go:linkname Fn5751 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5751
func Fn5751(*base.Module, int32, int32)

//go:linkname Fn5752 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5752
func Fn5752(*base.Module, int32)

//go:linkname Fn5753 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn5753
func Fn5753(*base.Module, int32, int32)

//go:linkname Fn5757 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn5757
func Fn5757(*base.Module, int32, int32, int32) int32

//go:linkname Fn5758 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn5758
func Fn5758(*base.Module, int32, int32) int32

//go:linkname Fn5759 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5759
func Fn5759(*base.Module, int32, int32)

//go:linkname Fn5777 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn5777
func Fn5777(*base.Module, int32, int32, int32) int32

//go:linkname Fn5778 github.com/syumai/go-php/internal/internal/wasm2go/p71.Fn5778
func Fn5778(*base.Module, int32, int32) int32

//go:linkname Fn5780 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn5780
func Fn5780(*base.Module, int32, int32) int32

//go:linkname Fn5781 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn5781
func Fn5781(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5782 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5782
func Fn5782(*base.Module, int32, int32) int32

//go:linkname Fn5850 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn5850
func Fn5850(*base.Module, int32)

//go:linkname Fn5858 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5858
func Fn5858(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5859 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn5859
func Fn5859(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5867 github.com/syumai/go-php/internal/internal/wasm2go/p40.Fn5867
func Fn5867(*base.Module, int32, int32, int32) int32

//go:linkname Fn5868 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn5868
func Fn5868(*base.Module, int32, int32, int32)

//go:linkname Fn5871 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5871
func Fn5871(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5874 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5874
func Fn5874(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5875 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn5875
func Fn5875(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5877 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5877
func Fn5877(*base.Module, int32, int32) int32

//go:linkname Fn5878 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn5878
func Fn5878(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5879 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn5879
func Fn5879(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5880 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5880
func Fn5880(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5881 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn5881
func Fn5881(*base.Module, int32, int32, int32) int32

//go:linkname Fn5882 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn5882
func Fn5882(*base.Module, int32, int32)

//go:linkname Fn5883 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn5883
func Fn5883(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5884 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5884
func Fn5884(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5887 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn5887
func Fn5887(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5888 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn5888
func Fn5888(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5889 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn5889
func Fn5889(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5890 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5890
func Fn5890(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5891 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn5891
func Fn5891(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5892 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn5892
func Fn5892(*base.Module, int32, int32, int32)

//go:linkname Fn5893 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn5893
func Fn5893(*base.Module, int32, int32) int32

//go:linkname Fn5894 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5894
func Fn5894(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn5895 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn5895
func Fn5895(*base.Module, int32, int32, int32)

//go:linkname Fn5896 github.com/syumai/go-php/internal/internal/wasm2go/p52.Fn5896
func Fn5896(*base.Module, int32, int32, int32)

//go:linkname Fn5897 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5897
func Fn5897(*base.Module, int32, int32, int32) int32

//go:linkname Fn6019 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn6019
func Fn6019(*base.Module, int32) int32

//go:linkname Fn12564 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn12564
func Fn12564(*base.Module, int32, int32, int32) int32

//go:linkname Fn12579 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn12579
func Fn12579(*base.Module, int32) int32

//go:linkname Fn12591 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn12591
func Fn12591(*base.Module, int32)

//go:linkname Fn12594 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn12594
func Fn12594(*base.Module, int32, int32)

//go:linkname Fn12596 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn12596
func Fn12596(*base.Module, int32, int32, int32)

//go:linkname Fn12597 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn12597
func Fn12597(*base.Module, int32)

//go:linkname Fn12600 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn12600
func Fn12600(*base.Module, int32) int32

//go:linkname Fn12625 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn12625
func Fn12625(*base.Module, int32, int32, int32) int32

//go:linkname Fn12626 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn12626
func Fn12626(*base.Module, int32, int32, int32) int32

//go:linkname Fn12627 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn12627
func Fn12627(*base.Module, int32) int32

//go:linkname Fn12743 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn12743
func Fn12743(*base.Module, int32, int32, int32) int32

//go:linkname Fn12747 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn12747
func Fn12747(*base.Module, int32) int32

//go:linkname Fn12748 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn12748
func Fn12748(*base.Module, int32, int32)

//go:linkname Fn12753 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn12753
func Fn12753(*base.Module, int32, int32) int32

//go:linkname Fn12755 github.com/syumai/go-php/internal/internal/wasm2go/p107.Fn12755
func Fn12755(*base.Module, int32)

//go:linkname Fn12770 github.com/syumai/go-php/internal/internal/wasm2go/p106.Fn12770
func Fn12770(*base.Module, int32, int32) int32

//go:linkname Fn12772 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn12772
func Fn12772(*base.Module, int32, int32)

//go:linkname Fn12776 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn12776
func Fn12776(*base.Module, int32, int32, int32) int32

//go:linkname Fn12778 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn12778
func Fn12778(*base.Module, int32, int32) int32

//go:linkname Fn12780 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn12780
func Fn12780(*base.Module, int32, int32)

//go:linkname Fn12794 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn12794
func Fn12794(*base.Module, int32, int32, int32)

//go:linkname Fn12797 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn12797
func Fn12797(*base.Module, int32, int32, int32) int32

//go:linkname Fn12798 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn12798
func Fn12798(*base.Module, int32, int32, int32) int32

//go:linkname Fn12801 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn12801
func Fn12801(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn12803 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn12803
func Fn12803(*base.Module, int32, int32) int32

//go:linkname Fn12805 github.com/syumai/go-php/internal/internal/wasm2go/p100.Fn12805
func Fn12805(*base.Module, int32, int32, int32) int32

//go:linkname Fn12806 github.com/syumai/go-php/internal/internal/wasm2go/p104.Fn12806
func Fn12806(*base.Module, int32, int32) int32

//go:linkname Fn12813 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn12813
func Fn12813(*base.Module, int32, int32)

//go:linkname Fn12814 github.com/syumai/go-php/internal/internal/wasm2go/p58.Fn12814
func Fn12814(*base.Module, int32, int32, int32)

//go:linkname Fn16239 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn16239
func Fn16239(*base.Module, int32, int32)

//go:linkname Fn16295 github.com/syumai/go-php/internal/internal/wasm2go/p5.Fn16295
func Fn16295(*base.Module, int32, int32, int32)

//go:linkname Fn16398 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn16398
func Fn16398(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16410 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16410
func Fn16410(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn16785 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn16785
func Fn16785(*base.Module, int32, int32, int32) int32

//go:linkname Fn16828 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn16828
func Fn16828(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn16872 github.com/syumai/go-php/internal/internal/wasm2go/p102.Fn16872
func Fn16872(*base.Module, int32, int32, int32, int32)

//go:linkname Fn16875 github.com/syumai/go-php/internal/internal/wasm2go/p7.Fn16875
func Fn16875(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn16915 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn16915
func Fn16915(*base.Module, int32, int32)

//go:linkname Fn16916 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn16916
func Fn16916(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn16954 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn16954
func Fn16954(*base.Module, int32, int32, int32)

//go:linkname Fn17051 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn17051
func Fn17051(*base.Module, int32, int32)

//go:linkname Fn17061 github.com/syumai/go-php/internal/internal/wasm2go/p43.Fn17061
func Fn17061(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn18452 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn18452
func Fn18452(*base.Module, int32) int32

//go:linkname Fn18505 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn18505
func Fn18505(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn18572 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn18572
func Fn18572(*base.Module, int32, int32, int32) int32

//go:linkname Fn18573 github.com/syumai/go-php/internal/internal/wasm2go/p105.Fn18573
func Fn18573(*base.Module, int32, int32, int32) int32

//go:linkname Fn18585 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn18585
func Fn18585(*base.Module, int32) int32

//go:linkname Fn18598 github.com/syumai/go-php/internal/internal/wasm2go/p45.Fn18598
func Fn18598(*base.Module, int32)

//go:linkname Fn18603 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn18603
func Fn18603(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn18607 github.com/syumai/go-php/internal/internal/wasm2go/p39.Fn18607
func Fn18607(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn18611 github.com/syumai/go-php/internal/internal/wasm2go/p48.Fn18611
func Fn18611(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn18614 github.com/syumai/go-php/internal/internal/wasm2go/p103.Fn18614
func Fn18614(*base.Module, int32, int64, int64, int32)

//go:linkname Fn18812 github.com/syumai/go-php/internal/internal/wasm2go/p101.Fn18812
func Fn18812(*base.Module, int32, int32, int32)
