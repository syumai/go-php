package internal

import (
	"context"
	"fmt"

	"github.com/syumai/go-php/internal/internal/wasm2go"
	"github.com/syumai/go-php/internal/internal/wasm2go/base"
)

// Run uses the generated service transport on a request-local Module.
// The generated package-level PhpRun uses a shared interpreter and host WASI.
func Run(ctx context.Context, source string) (result string, err error) {
	defer func() {
		if trap := recover(); trap != nil {
			err = fmt.Errorf("PHP guest trap: %v", trap)
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	}()
	wasi := base.NewWASI(base.WASIConfig{})
	defer wasi.CloseAll()
	m := &Module{g: wasm2go.NewWithWASI(wasi)}
	defer wasm2go.ReleaseMemory(m.g)
	wasm2go.SetMaxMemory(m.g, 256<<20)
	stop := context.AfterFunc(ctx, m.g.Interrupt)
	defer stop()
	wasm2go.Initialize(m.g)
	_ = wasm2go.WasmInit(m.g)
	req := pbAppendString(pbNewBuf(), 1, source)
	resp, err := m.invoke(0, 0, req, wasm2go.Inv_0_0)
	if err != nil {
		return "", err
	}
	if err = pbExtractError(resp); err != nil {
		return "", err
	}
	return readScalarAtField(resp, 1, (*pbReader).readString), nil
}
