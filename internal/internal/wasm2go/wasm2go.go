package wasm2go

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p59"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p60"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p61"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p62"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p63"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p64"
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
	if __memcap < 29556736 {
		__memcap = 29556736
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(29556736), uint64(__memcap))
	m.MemSize.Store(29556736)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = functionTables.Get().(*functionTable)[:]
	m.G0 = int32(8388608)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_12_0(m)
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
	InitElemSeg_60_1(m)
	InitElemSeg_61_0(m)
	InitElemSeg_61_1(m)
	InitElemSeg_62_0(m)
	InitElemSeg_62_1(m)
	InitElemSeg_63_0(m)
	InitElemSeg_63_1(m)
	InitElemSeg_63_2(m)
	InitElemSeg_63_3(m)
	InitElemSeg_63_4(m)
	InitElemSeg_64_0(m)
	InitElemSeg_64_1(m)
	InitElemSeg_64_2(m)
	InitElemSeg_64_3(m)
	m.DataEnd = 12620131
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 36945920)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 29556736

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
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_12_0(m)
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
	InitElemSeg_60_1(m)
	InitElemSeg_61_0(m)
	InitElemSeg_61_1(m)
	InitElemSeg_62_0(m)
	InitElemSeg_62_1(m)
	InitElemSeg_63_0(m)
	InitElemSeg_63_1(m)
	InitElemSeg_63_2(m)
	InitElemSeg_63_3(m)
	InitElemSeg_63_4(m)
	InitElemSeg_64_0(m)
	InitElemSeg_64_1(m)
	InitElemSeg_64_2(m)
	InitElemSeg_64_3(m)
	m.DataEnd = 12620131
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
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_12_0(m)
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
	InitElemSeg_60_1(m)
	InitElemSeg_61_0(m)
	InitElemSeg_61_1(m)
	InitElemSeg_62_0(m)
	InitElemSeg_62_1(m)
	InitElemSeg_63_0(m)
	InitElemSeg_63_1(m)
	InitElemSeg_63_2(m)
	InitElemSeg_63_3(m)
	InitElemSeg_63_4(m)
	InitElemSeg_64_0(m)
	InitElemSeg_64_1(m)
	InitElemSeg_64_2(m)
	InitElemSeg_64_3(m)
	m.DataEnd = 12620131
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	wasm2goData_data_bin := initialImage()
	copy(m.Memory[8388608:], wasm2goData_data_bin[0:968585])
	copy(m.Memory[9358244:], wasm2goData_data_bin[968585:978798])
	copy(m.Memory[9369700:], wasm2goData_data_bin[978798:985307])
	copy(m.Memory[9377236:], wasm2goData_data_bin[985307:1062700])
	copy(m.Memory[9455692:], wasm2goData_data_bin[1062700:1065741])
	copy(m.Memory[9459820:], wasm2goData_data_bin[1065741:1077334])
	copy(m.Memory[9472732:], wasm2goData_data_bin[1077334:1081235])
	copy(m.Memory[9477996:], wasm2goData_data_bin[1081235:1095248])
	copy(m.Memory[9493216:], wasm2goData_data_bin[1095248:1095289])
	copy(m.Memory[9494812:], wasm2goData_data_bin[1095289:1096710])
	copy(m.Memory[9498700:], wasm2goData_data_bin[1096710:1099079])
	copy(m.Memory[9502748:], wasm2goData_data_bin[1099079:1100848])
	copy(m.Memory[9506060:], wasm2goData_data_bin[1100848:1115677])
	copy(m.Memory[9521928:], wasm2goData_data_bin[1115677:1140474])
	copy(m.Memory[9547812:], wasm2goData_data_bin[1140474:1156631])
	copy(m.Memory[9565800:], wasm2goData_data_bin[1156631:2481539])
	copy(m.Memory[10892148:], wasm2goData_data_bin[2481539:2514303])
	copy(m.Memory[10929808:], wasm2goData_data_bin[2514303:2909927])
	copy(m.Memory[11330637:], wasm2goData_data_bin[2909927:2950601])
	copy(m.Memory[11373164:], wasm2goData_data_bin[2950601:2954460])
	copy(m.Memory[11378304:], wasm2goData_data_bin[2954460:2956775])
	copy(m.Memory[11381648:], wasm2goData_data_bin[2956775:2957966])
	copy(m.Memory[11384348:], wasm2goData_data_bin[2957966:2959193])
	copy(m.Memory[11386608:], wasm2goData_data_bin[2959193:4073270])
	copy(m.Memory[12502078:], wasm2goData_data_bin[4073270:4086952])
	copy(m.Memory[12518482:], wasm2goData_data_bin[4086952:4105873])
	copy(m.Memory[12540577:], wasm2goData_data_bin[4105873:4130694])
	copy(m.Memory[12569867:], wasm2goData_data_bin[4130694:4159912])
	copy(m.Memory[12603797:], wasm2goData_data_bin[4159912:4176246])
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

type functionTable [6097]any

var functionTables = sync.Pool{New: func() any { return new(functionTable) }}
