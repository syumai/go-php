package wasm2go

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p102"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p103"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p104"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p105"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p106"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p107"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 30539776 {
		__memcap = 30539776
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(30539776), uint64(__memcap))
	m.MemSize.Store(30539776)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_100_1(m)
	InitElemSeg_101_0(m)
	InitElemSeg_101_1(m)
	InitElemSeg_102_0(m)
	InitElemSeg_102_1(m)
	InitElemSeg_103_0(m)
	InitElemSeg_103_1(m)
	InitElemSeg_104_0(m)
	InitElemSeg_104_1(m)
	InitElemSeg_105_0(m)
	InitElemSeg_105_1(m)
	InitElemSeg_105_2(m)
	InitElemSeg_105_3(m)
	InitElemSeg_106_0(m)
	InitElemSeg_106_1(m)
	InitElemSeg_106_2(m)
	InitElemSeg_106_3(m)
	InitElemSeg_106_4(m)
	InitElemSeg_106_5(m)
	InitElemSeg_106_6(m)
	InitElemSeg_106_7(m)
	InitElemSeg_106_8(m)
	InitElemSeg_107_0(m)
	InitElemSeg_107_1(m)
	InitElemSeg_107_2(m)
	InitElemSeg_107_3(m)
	InitElemSeg_107_4(m)
	InitElemSeg_107_5(m)
	InitElemSeg_107_6(m)
	InitElemSeg_107_7(m)
	InitElemSeg_107_8(m)
	InitElemSeg_107_9(m)
	InitElemSeg_107_10(m)
	InitElemSeg_107_11(m)
	m.DataEnd = 13593523
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 38174720)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 30539776

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_100_1(m)
	InitElemSeg_101_0(m)
	InitElemSeg_101_1(m)
	InitElemSeg_102_0(m)
	InitElemSeg_102_1(m)
	InitElemSeg_103_0(m)
	InitElemSeg_103_1(m)
	InitElemSeg_104_0(m)
	InitElemSeg_104_1(m)
	InitElemSeg_105_0(m)
	InitElemSeg_105_1(m)
	InitElemSeg_105_2(m)
	InitElemSeg_105_3(m)
	InitElemSeg_106_0(m)
	InitElemSeg_106_1(m)
	InitElemSeg_106_2(m)
	InitElemSeg_106_3(m)
	InitElemSeg_106_4(m)
	InitElemSeg_106_5(m)
	InitElemSeg_106_6(m)
	InitElemSeg_106_7(m)
	InitElemSeg_106_8(m)
	InitElemSeg_107_0(m)
	InitElemSeg_107_1(m)
	InitElemSeg_107_2(m)
	InitElemSeg_107_3(m)
	InitElemSeg_107_4(m)
	InitElemSeg_107_5(m)
	InitElemSeg_107_6(m)
	InitElemSeg_107_7(m)
	InitElemSeg_107_8(m)
	InitElemSeg_107_9(m)
	InitElemSeg_107_10(m)
	InitElemSeg_107_11(m)
	m.DataEnd = 13593523
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_100_1(m)
	InitElemSeg_101_0(m)
	InitElemSeg_101_1(m)
	InitElemSeg_102_0(m)
	InitElemSeg_102_1(m)
	InitElemSeg_103_0(m)
	InitElemSeg_103_1(m)
	InitElemSeg_104_0(m)
	InitElemSeg_104_1(m)
	InitElemSeg_105_0(m)
	InitElemSeg_105_1(m)
	InitElemSeg_105_2(m)
	InitElemSeg_105_3(m)
	InitElemSeg_106_0(m)
	InitElemSeg_106_1(m)
	InitElemSeg_106_2(m)
	InitElemSeg_106_3(m)
	InitElemSeg_106_4(m)
	InitElemSeg_106_5(m)
	InitElemSeg_106_6(m)
	InitElemSeg_106_7(m)
	InitElemSeg_106_8(m)
	InitElemSeg_107_0(m)
	InitElemSeg_107_1(m)
	InitElemSeg_107_2(m)
	InitElemSeg_107_3(m)
	InitElemSeg_107_4(m)
	InitElemSeg_107_5(m)
	InitElemSeg_107_6(m)
	InitElemSeg_107_7(m)
	InitElemSeg_107_8(m)
	InitElemSeg_107_9(m)
	InitElemSeg_107_10(m)
	InitElemSeg_107_11(m)
	m.DataEnd = 13593523
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	wasm2goData_data_bin := initialImage()
	copy(m.Memory[8388608:], wasm2goData_data_bin[0:1199593])
	copy(m.Memory[9589252:], wasm2goData_data_bin[1199593:1209806])
	copy(m.Memory[9600708:], wasm2goData_data_bin[1209806:1216315])
	copy(m.Memory[9608244:], wasm2goData_data_bin[1216315:1294700])
	copy(m.Memory[9687692:], wasm2goData_data_bin[1294700:1297741])
	copy(m.Memory[9691820:], wasm2goData_data_bin[1297741:1309334])
	copy(m.Memory[9704732:], wasm2goData_data_bin[1309334:1313235])
	copy(m.Memory[9709996:], wasm2goData_data_bin[1313235:1327248])
	copy(m.Memory[9725216:], wasm2goData_data_bin[1327248:1327289])
	copy(m.Memory[9726812:], wasm2goData_data_bin[1327289:1328710])
	copy(m.Memory[9730700:], wasm2goData_data_bin[1328710:1331079])
	copy(m.Memory[9734748:], wasm2goData_data_bin[1331079:1332848])
	copy(m.Memory[9738060:], wasm2goData_data_bin[1332848:1347677])
	copy(m.Memory[9753928:], wasm2goData_data_bin[1347677:1372474])
	copy(m.Memory[9779812:], wasm2goData_data_bin[1372474:1388631])
	copy(m.Memory[9797800:], wasm2goData_data_bin[1388631:3012227])
	copy(m.Memory[11422836:], wasm2goData_data_bin[3012227:3044991])
	copy(m.Memory[11460496:], wasm2goData_data_bin[3044991:3440615])
	copy(m.Memory[11861325:], wasm2goData_data_bin[3440615:3481289])
	copy(m.Memory[11903852:], wasm2goData_data_bin[3481289:3485148])
	copy(m.Memory[11908992:], wasm2goData_data_bin[3485148:3487463])
	copy(m.Memory[11912336:], wasm2goData_data_bin[3487463:3488654])
	copy(m.Memory[11915036:], wasm2goData_data_bin[3488654:3489881])
	copy(m.Memory[11917296:], wasm2goData_data_bin[3489881:3942637])
	copy(m.Memory[12371492:], wasm2goData_data_bin[3942637:5038102])
	copy(m.Memory[13468350:], wasm2goData_data_bin[5038102:5051784])
	copy(m.Memory[13484754:], wasm2goData_data_bin[5051784:5070705])
	copy(m.Memory[13506849:], wasm2goData_data_bin[5070705:5095526])
	copy(m.Memory[13536139:], wasm2goData_data_bin[5095526:5124744])
	copy(m.Memory[13570069:], wasm2goData_data_bin[5124744:5148198])
}

// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func Initialize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn35(m)
}
func WasmAlloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn36(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn37(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn52(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn54(m)
}
func WasmShutdown(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn55(m)
}
func Inv_0_0(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn38(m, l0, l1)
	return
}
func Inv_0_1(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn50(m, l0, l1)
	return
}
func Inv_0_2(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn51(m, l0, l1)
	return
}

// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}

// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int32) int32 {
	return base.MemoryGrow(m, pages)
}

// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
	if len(m.T0) == len(functionTable{}) {
		table := (*functionTable)(m.T0)
		m.T0 = nil
		clear(table[:])
		functionTables.Put(table)
	}
}

//go:embed data.bin.gz
var compressedImage []byte

type functionTable [11962]any

var functionTables = sync.Pool{New: func() any { return new(functionTable) }}
