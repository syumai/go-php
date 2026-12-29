package internal

import (
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/syumai/phpwasm2go"
	"github.com/syumai/phpwasm2go/base"
)

const defaultMemoryLimit = 256 << 20

// MemoryLimit validates a byte ceiling before converting it to a mapping size.
func MemoryLimit(n uint64) (int, error) {
	if n == 0 {
		return defaultMemoryLimit, nil
	}
	if n < wasm2go.InitialMemoryBytes || n > base.WasmMemHardCap() || n > math.MaxInt {
		return 0, fmt.Errorf("PHP linear memory limit must be between %d and %d bytes", wasm2go.InitialMemoryBytes, min(uint64(math.MaxInt), base.WasmMemHardCap()))
	}
	return int(n), nil
}

// The first interpreter pays no snapshot cost. On the next construction
// capture only static data, before any PHP, WASI or extension initialization.
// Never publish the request heap, environment, random state or open files.
type dataTemplate struct {
	used  atomic.Bool
	once  sync.Once
	image *base.SharedImage
	pool  *os.File
}

var processData dataTemplate

type mapping struct {
	memory  []byte
	cleanup runtime.Cleanup
}

func unmap(mem []byte) { _ = base.UnmapMemory(mem) }

func (t *dataTemplate) newModule(wasi *base.WasiStubs, owned *mapping, limit int) *base.Module {
	if t.pool != nil {
		// Use the runtime allocator to preserve guest guard pages and reservation limits.
		mem, err := base.MapMemory(limit)
		if err != nil {
			return wasm2go.NewWithWASI(wasi)
		}
		if _, err = t.pool.ReadAt(mem[:wasm2go.InitialMemoryBytes], 0); err != nil {
			// A short read can leave arbitrary bytes in zero-filled regions.
			unmap(mem)
			return wasm2go.NewWithWASI(wasi)
		}
		owned.memory = mem
		return owned.adopt(wasi)
	}
	if os.Getenv("GO_PHP_NO_SHARED_IMAGE") != "" || !t.used.Swap(true) {
		return wasm2go.NewWithWASI(wasi)
	}
	var fresh *base.Module
	t.once.Do(func() {
		fresh = wasm2go.NewWithWASI(wasi)
		t.image = base.NewSharedMemoryImage(wasm2go.InitialMemoryBytes, func(w io.WriterAt) error {
			_, err := w.WriteAt(fresh.Memory[:fresh.DataEnd], 0)
			return err
		})
	})
	if fresh != nil {
		return fresh
	}
	if t.image != nil {
		if mem, err := t.image.Memory(limit); err == nil {
			owned.memory = mem
			return owned.adopt(wasi)
		}
	}
	return wasm2go.NewWithWASI(wasi)
}

func (m *mapping) adopt(wasi *base.WasiStubs) *base.Module {
	mod := wasm2go.NewWithMemory(wasi, m.memory, wasm2go.InitialMemoryBytes)
	m.cleanup = runtime.AddCleanup(mod, unmap, m.memory)
	return mod
}
