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
}

var processData dataTemplate

type mapping struct {
	memory  []byte
	cleanup runtime.Cleanup
}

func unmap(mem []byte) { _ = base.UnmapMemory(mem) }

func (t *dataTemplate) newModule(wasi *base.WasiStubs, owned *mapping, limit int) *base.Module {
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
			mod := wasm2go.NewWithMemory(wasi, mem, wasm2go.InitialMemoryBytes)
			owned.cleanup = runtime.AddCleanup(mod, unmap, mem)
			return mod
		}
	}
	return wasm2go.NewWithWASI(wasi)
}
