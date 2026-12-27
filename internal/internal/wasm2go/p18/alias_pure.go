//go:build !amd64 && (!arm64 || go1.27)

package p18

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn250 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn250
func Fn250(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn266 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn266
func Fn266(*base.Module, int32, int32, int32) int32

//go:linkname Fn268 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn268
func Fn268(*base.Module, int32, int32, int32)

//go:linkname Fn418 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn418
func Fn418(*base.Module, int32)

//go:linkname Fn576 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn576
func Fn576(*base.Module, int32) int32

//go:linkname Fn579 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn579
func Fn579(*base.Module, int32) int32

//go:linkname Fn583 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn583
func Fn583(*base.Module, int32, int32) int32

//go:linkname Fn584 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn584
func Fn584(*base.Module, int32, int32, int32) int32

//go:linkname Fn587 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn587
func Fn587(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn592 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn592
func Fn592(*base.Module, int32, int32) int32

//go:linkname Fn603 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn603
func Fn603(*base.Module, int32)

//go:linkname Fn668 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn668
func Fn668(*base.Module, int32) int32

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

//go:linkname Fn4425 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4425
func Fn4425(*base.Module, int32, int32) int32

//go:linkname Fn4469 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4469
func Fn4469(*base.Module, int32, int32, int32)

//go:linkname Fn4471 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4471
func Fn4471(*base.Module, int32, int32, int32)

//go:linkname Fn4490 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4490
func Fn4490(*base.Module, int32) int32

//go:linkname Fn4506 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn4506
func Fn4506(*base.Module, int32, int32, int32) int32

//go:linkname Fn4509 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4509
func Fn4509(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4513 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4513
func Fn4513(*base.Module, int32) int32

//go:linkname Fn4541 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn4541
func Fn4541(*base.Module, int32, int32, int32) int32

//go:linkname Fn4553 github.com/syumai/go-php/internal/internal/wasm2go/p63.Fn4553
func Fn4553(*base.Module, int32, int32, int32) int32

//go:linkname Fn4568 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn4568
func Fn4568(*base.Module, int32)

//go:linkname Fn4570 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4570
func Fn4570(*base.Module, int32)

//go:linkname Fn4651 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4651
func Fn4651(*base.Module, int32)

//go:linkname Fn4652 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4652
func Fn4652(*base.Module, int32)

//go:linkname Fn4658 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn4658
func Fn4658(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4670 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn4670
func Fn4670(*base.Module, int32)

//go:linkname Fn4677 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4677
func Fn4677(*base.Module, int32) int32

//go:linkname Fn4691 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4691
func Fn4691(*base.Module, int32) int32

//go:linkname Fn4700 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4700
func Fn4700(*base.Module, int32, int32, int32) int32

//go:linkname Fn4701 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4701
func Fn4701(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4720 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4720
func Fn4720(*base.Module, int32, int32, int32) int32

//go:linkname Fn4721 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4721
func Fn4721(*base.Module, int32, int32, int32) int32

//go:linkname Fn4735 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4735
func Fn4735(*base.Module, int32, int32) int32

//go:linkname Fn4773 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn4773
func Fn4773(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4774 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4774
func Fn4774(*base.Module, int32) int32

//go:linkname Fn4782 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn4782
func Fn4782(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4783 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn4783
func Fn4783(*base.Module) int32

//go:linkname Fn4784 github.com/syumai/go-php/internal/internal/wasm2go/p90.Fn4784
func Fn4784(*base.Module, int32) int32

//go:linkname Fn4791 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4791
func Fn4791(*base.Module, int32)

//go:linkname Fn4793 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4793
func Fn4793(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4794 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4794
func Fn4794(*base.Module, int32, int32, int32) int32

//go:linkname Fn4795 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4795
func Fn4795(*base.Module, int32, int32, int32) int32

//go:linkname Fn4796 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn4796
func Fn4796(*base.Module, int32, int32) int32

//go:linkname Fn4797 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4797
func Fn4797(*base.Module, int32, int32) int32

//go:linkname Fn4798 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4798
func Fn4798(*base.Module, int32, int32, int32) int32

//go:linkname Fn4799 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn4799
func Fn4799(*base.Module, int32, int32, int32) int32

//go:linkname Fn4800 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4800
func Fn4800(*base.Module, int32) int32

//go:linkname Fn4802 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn4802
func Fn4802(*base.Module, int32, int32) int32

//go:linkname Fn4804 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4804
func Fn4804(*base.Module, int32, int32, int32) int32

//go:linkname Fn4806 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4806
func Fn4806(*base.Module, int32, int32, int32) int32

//go:linkname Fn4808 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4808
func Fn4808(*base.Module, int32, int32, int32)

//go:linkname Fn4817 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4817
func Fn4817(*base.Module, int32) int32

//go:linkname Fn4819 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn4819
func Fn4819(*base.Module, int32)

//go:linkname Fn4822 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn4822
func Fn4822(*base.Module, int32, int32, int32) int32

//go:linkname Fn4827 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4827
func Fn4827(*base.Module, int32)

//go:linkname Fn4829 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4829
func Fn4829(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4830 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4831 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4831
func Fn4831(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4832 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4832
func Fn4832(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4834 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4834
func Fn4834(*base.Module, int32)

//go:linkname Fn4837 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn4837
func Fn4837(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4839 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4839
func Fn4839(*base.Module, int32) int32

//go:linkname Fn4840 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4840
func Fn4840(*base.Module, int32) int32

//go:linkname Fn4844 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn4844
func Fn4844(*base.Module, int32) int32

//go:linkname Fn4845 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn4845
func Fn4845(*base.Module, int32, int32, int32)

//go:linkname Fn4846 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn4846
func Fn4846(*base.Module, int32, int32, int32) int32

//go:linkname Fn4849 github.com/syumai/go-php/internal/internal/wasm2go/p62.Fn4849
func Fn4849(*base.Module, int32)

//go:linkname Fn4855 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4855
func Fn4855(*base.Module, int32, int32)

//go:linkname Fn4856 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn4856
func Fn4856(*base.Module, int32, int32, int32)

//go:linkname Fn4857 github.com/syumai/go-php/internal/internal/wasm2go/p68.Fn4857
func Fn4857(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4860 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4860
func Fn4860(*base.Module, int32) int32

//go:linkname Fn4868 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4868
func Fn4868(*base.Module, int32) int32

//go:linkname Fn4875 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn4875
func Fn4875(*base.Module)

//go:linkname Fn4888 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4888
func Fn4888(*base.Module, int32, int32, int32)

//go:linkname Fn4889 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn4889
func Fn4889(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4890 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4890
func Fn4890(*base.Module, int32) int32

//go:linkname Fn4891 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn4891
func Fn4891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4892 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4892
func Fn4892(*base.Module, int32, int32, int32)

//go:linkname Fn4893 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn4893
func Fn4893(*base.Module, int32, int32, int32) int32

//go:linkname Fn4894 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4894
func Fn4894(*base.Module, int32) int32

//go:linkname Fn4898 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn4898
func Fn4898(*base.Module, int32, int32, int32)

//go:linkname Fn4900 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4900
func Fn4900(*base.Module, int32) int32

//go:linkname Fn4901 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4901
func Fn4901(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4902 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn4902
func Fn4902(*base.Module, int32, int32, int32)

//go:linkname Fn4903 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4903
func Fn4903(*base.Module, int32, int32, int32)

//go:linkname Fn4905 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4905
func Fn4905(*base.Module, int32, int32)

//go:linkname Fn4906 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn4906
func Fn4906(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4907 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4907
func Fn4907(*base.Module, int32, int32)

//go:linkname Fn4908 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn4908
func Fn4908(*base.Module, int32, int32, int32)

//go:linkname Fn4909 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn4909
func Fn4909(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4910 github.com/syumai/go-php/internal/internal/wasm2go/p70.Fn4910
func Fn4910(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4911 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4911
func Fn4911(*base.Module, int32) int32

//go:linkname Fn4914 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn4914
func Fn4914(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4915 github.com/syumai/go-php/internal/internal/wasm2go/p80.Fn4915
func Fn4915(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4917 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn4917
func Fn4917(*base.Module, int32, int32, int32) int32

//go:linkname Fn4918 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4918
func Fn4918(*base.Module, int32, int32, int32) int32

//go:linkname Fn4919 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn4919
func Fn4919(*base.Module, int32, int32, int32)

//go:linkname Fn4921 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn4921
func Fn4921(*base.Module, int32, int32) int32

//go:linkname Fn4922 github.com/syumai/go-php/internal/internal/wasm2go/p54.Fn4922
func Fn4922(*base.Module, int32, int32) int32

//go:linkname Fn4924 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4924
func Fn4924(*base.Module)

//go:linkname Fn4925 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4925
func Fn4925(*base.Module)

//go:linkname Fn4926 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn4926
func Fn4926(*base.Module, int32) int32

//go:linkname Fn4927 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn4927
func Fn4927(*base.Module, int32, int32, int32) int32

//go:linkname Fn4930 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn4930
func Fn4930(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4934 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn4934
func Fn4934(*base.Module, int32) int32

//go:linkname Fn4936 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn4936
func Fn4936(*base.Module, int32)

//go:linkname Fn4960 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4960
func Fn4960(*base.Module) int32

//go:linkname Fn4962 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn4962
func Fn4962(*base.Module) int32

//go:linkname Fn4981 github.com/syumai/go-php/internal/internal/wasm2go/p92.Fn4981
func Fn4981(*base.Module, int32)

//go:linkname Fn4987 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn4987
func Fn4987(*base.Module, int32, int32, int32) int32

//go:linkname Fn5027 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5027
func Fn5027(*base.Module, int32, int32) int32

//go:linkname Fn5028 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5028
func Fn5028(*base.Module, int32) int32

//go:linkname Fn5113 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5113
func Fn5113(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5121 github.com/syumai/go-php/internal/internal/wasm2go/p83.Fn5121
func Fn5121(*base.Module, int32, int32, int32)

//go:linkname Fn5156 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn5156
func Fn5156(*base.Module, int32, int32) int32

//go:linkname Fn5158 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5158
func Fn5158(*base.Module, int32)

//go:linkname Fn5171 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn5171
func Fn5171(*base.Module, int32) int32

//go:linkname Fn5175 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn5175
func Fn5175(*base.Module, int32, int32, int32) int32

//go:linkname Fn5238 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5238
func Fn5238(*base.Module, int32, int32)

//go:linkname Fn5246 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5246
func Fn5246(*base.Module, int32, int32, int32) int32

//go:linkname Fn5251 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5251
func Fn5251(*base.Module, int32)

//go:linkname Fn5295 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5295
func Fn5295(*base.Module, int32, int32) int32

//go:linkname Fn5349 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn5349
func Fn5349(*base.Module, int32)

//go:linkname Fn5401 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5401
func Fn5401(*base.Module, int32)

//go:linkname Fn5403 github.com/syumai/go-php/internal/internal/wasm2go/p72.Fn5403
func Fn5403(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5406 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5406
func Fn5406(*base.Module, int32)

//go:linkname Fn5408 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn5408
func Fn5408(*base.Module, int32)

//go:linkname Fn5410 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5410
func Fn5410(*base.Module, int32, int32) int32

//go:linkname Fn5420 github.com/syumai/go-php/internal/internal/wasm2go/p73.Fn5420
func Fn5420(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5433 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5433
func Fn5433(*base.Module, int32, int32) int32

//go:linkname Fn5436 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5436
func Fn5436(*base.Module, int32, int32) int32

//go:linkname Fn5440 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5440
func Fn5440(*base.Module, int32)

//go:linkname Fn5448 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn5448
func Fn5448(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5454 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5454
func Fn5454(*base.Module, int32, int32, int32) int32

//go:linkname Fn5462 github.com/syumai/go-php/internal/internal/wasm2go/p60.Fn5462
func Fn5462(*base.Module, int32, int32, int32) int32

//go:linkname Fn5467 github.com/syumai/go-php/internal/internal/wasm2go/p77.Fn5467
func Fn5467(*base.Module, int32, int32, int32) int32

//go:linkname Fn5479 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5479
func Fn5479(*base.Module, int32, int32)

//go:linkname Fn5485 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5485
func Fn5485(*base.Module, int32, int32) int32

//go:linkname Fn5490 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn5490
func Fn5490(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5492 github.com/syumai/go-php/internal/internal/wasm2go/p89.Fn5492
func Fn5492(*base.Module, int32)

//go:linkname Fn5507 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn5507
func Fn5507(*base.Module, int32)

//go:linkname Fn5514 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5514
func Fn5514(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5525 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5525
func Fn5525(*base.Module, int32)

//go:linkname Fn5526 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn5526
func Fn5526(*base.Module, int32, int32)

//go:linkname Fn5528 github.com/syumai/go-php/internal/internal/wasm2go/p82.Fn5528
func Fn5528(*base.Module, int32)

//go:linkname Fn5529 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn5529
func Fn5529(*base.Module, int32)

//go:linkname Fn5532 github.com/syumai/go-php/internal/internal/wasm2go/p57.Fn5532
func Fn5532(*base.Module, int32, int32)

//go:linkname Fn5547 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn5547
func Fn5547(*base.Module, int32, int32, int32) int32

//go:linkname Fn5550 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn5550
func Fn5550(*base.Module, int32) int32

//go:linkname Fn5552 github.com/syumai/go-php/internal/internal/wasm2go/p79.Fn5552
func Fn5552(*base.Module, int32, int32) int32

//go:linkname Fn5577 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5577
func Fn5577(*base.Module, int32)

//go:linkname Fn5607 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5607
func Fn5607(*base.Module, int32) int32

//go:linkname Fn5608 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn5608
func Fn5608(*base.Module, int32) int32

//go:linkname Fn5613 github.com/syumai/go-php/internal/internal/wasm2go/p75.Fn5613
func Fn5613(*base.Module, int32)

//go:linkname Fn5663 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn5663
func Fn5663(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5664 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn5664
func Fn5664(*base.Module, int32, int32)

//go:linkname Fn5667 github.com/syumai/go-php/internal/internal/wasm2go/p87.Fn5667
func Fn5667(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn5669 github.com/syumai/go-php/internal/internal/wasm2go/p85.Fn5669
func Fn5669(*base.Module, int32, int32, int32) int32

//go:linkname Fn5670 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn5670
func Fn5670(*base.Module, int32)

//go:linkname Fn5672 github.com/syumai/go-php/internal/internal/wasm2go/p38.Fn5672
func Fn5672(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6016 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn6016
func Fn6016(*base.Module)

//go:linkname Fn6019 github.com/syumai/go-php/internal/internal/wasm2go/p93.Fn6019
func Fn6019(*base.Module, int32)

//go:linkname Fn6021 github.com/syumai/go-php/internal/internal/wasm2go/p98.Fn6021
func Fn6021(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn6024 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn6024
func Fn6024(*base.Module, int32, int32, int32)

//go:linkname Fn6026 github.com/syumai/go-php/internal/internal/wasm2go/p84.Fn6026
func Fn6026(*base.Module, int32) int32

//go:linkname Fn6029 github.com/syumai/go-php/internal/internal/wasm2go/p69.Fn6029
func Fn6029(*base.Module, int32)

//go:linkname Fn6038 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn6038
func Fn6038(*base.Module, int32)

//go:linkname Fn6040 github.com/syumai/go-php/internal/internal/wasm2go/p6.Fn6040
func Fn6040(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6050 github.com/syumai/go-php/internal/internal/wasm2go/p55.Fn6050
func Fn6050(*base.Module, int32)

//go:linkname Fn6051 github.com/syumai/go-php/internal/internal/wasm2go/p97.Fn6051
func Fn6051(*base.Module) int32

//go:linkname Fn6061 github.com/syumai/go-php/internal/internal/wasm2go/p67.Fn6061
func Fn6061(*base.Module, int32, int32) int32

//go:linkname Fn6083 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn6083
func Fn6083(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6118 github.com/syumai/go-php/internal/internal/wasm2go/p6.Fn6118
func Fn6118(*base.Module, int32) int32

//go:linkname Fn6130 github.com/syumai/go-php/internal/internal/wasm2go/p47.Fn6130
func Fn6130(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6137 github.com/syumai/go-php/internal/internal/wasm2go/p76.Fn6137
func Fn6137(*base.Module, int32, int32, int32)

//go:linkname Fn15322 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15322
func Fn15322(*base.Module, int32, int32, int32)

//go:linkname Fn15327 github.com/syumai/go-php/internal/internal/wasm2go/p95.Fn15327
func Fn15327(*base.Module, int32, int32)

//go:linkname Fn15333 github.com/syumai/go-php/internal/internal/wasm2go/p81.Fn15333
func Fn15333(*base.Module, int64) int32

//go:linkname Fn15339 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15339
func Fn15339(*base.Module, int32) float64

//go:linkname Fn15340 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15340
func Fn15340(*base.Module, int32, int32) int32

//go:linkname Fn15347 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn15347
func Fn15347(*base.Module, int32, int64) int32

//go:linkname Fn15446 github.com/syumai/go-php/internal/internal/wasm2go/p99.Fn15446
func Fn15446(*base.Module, int32, int32) int32

//go:linkname Fn15477 github.com/syumai/go-php/internal/internal/wasm2go/p51.Fn15477
func Fn15477(*base.Module, int32, int32) int32

//go:linkname Fn15546 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn15546
func Fn15546(*base.Module, int32, int32, int32) int32

//go:linkname Fn15550 github.com/syumai/go-php/internal/internal/wasm2go/p53.Fn15550
func Fn15550(*base.Module, int32, int32) int32

//go:linkname Fn15644 github.com/syumai/go-php/internal/internal/wasm2go/p59.Fn15644
func Fn15644(*base.Module, int32)

//go:linkname Fn16318 github.com/syumai/go-php/internal/internal/wasm2go/p74.Fn16318
func Fn16318(*base.Module, int32)

//go:linkname Fn16329 github.com/syumai/go-php/internal/internal/wasm2go/p86.Fn16329
func Fn16329(*base.Module, int32) int32

//go:linkname Fn16331 github.com/syumai/go-php/internal/internal/wasm2go/p61.Fn16331
func Fn16331(*base.Module, int32, int32, int32) int32

//go:linkname Fn16332 github.com/syumai/go-php/internal/internal/wasm2go/p64.Fn16332
func Fn16332(*base.Module, int32, int32) int32

//go:linkname Fn17657 github.com/syumai/go-php/internal/internal/wasm2go/p91.Fn17657
func Fn17657(*base.Module, int32, int32, int32) int32

//go:linkname Fn17662 github.com/syumai/go-php/internal/internal/wasm2go/p78.Fn17662
func Fn17662(*base.Module, int32, int32) int32

//go:linkname Fn17663 github.com/syumai/go-php/internal/internal/wasm2go/p96.Fn17663
func Fn17663(*base.Module, int32, int32) int32

//go:linkname Fn17670 github.com/syumai/go-php/internal/internal/wasm2go/p88.Fn17670
func Fn17670(*base.Module, int32) int32

//go:linkname Fn17682 github.com/syumai/go-php/internal/internal/wasm2go/p41.Fn17682
func Fn17682(*base.Module, int32)

//go:linkname Fn17888 github.com/syumai/go-php/internal/internal/wasm2go/p94.Fn17888
func Fn17888(*base.Module, int32, int32, int32)
