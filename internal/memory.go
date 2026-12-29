package internal

import (
	"io"
	"os"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/syumai/phpwasm2go"
	"github.com/syumai/phpwasm2go/base"
)

const memoryLimit = 256 << 20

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

func (t *dataTemplate) newModule(wasi *base.WasiStubs, owned *mapping) *base.Module {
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
		if mem, err := t.image.Memory(memoryLimit); err == nil {
			owned.memory = mem
			mod := wasm2go.NewWithMemory(wasi, mem, wasm2go.InitialMemoryBytes)
			owned.cleanup = runtime.AddCleanup(mod, unmap, mem)
			return mod
		}
	}
	return wasm2go.NewWithWASI(wasi)
}
