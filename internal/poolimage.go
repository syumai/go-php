package internal

import (
	"fmt"
	"os"

	"github.com/syumai/phpwasm2go"
)

// NewPoolImage publishes only pre-initialization data, using a read-only
// descriptor inherited by the pool. No named file survives publication.
func NewPoolImage() (*os.File, error) {
	f, err := os.CreateTemp("", "gphp-pool-*")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	defer os.Remove(f.Name())
	data := make([]byte, wasm2go.InitialMemoryBytes)
	wasm2go.InstallDataSegments(data)
	if _, err = f.Write(data); err != nil {
		return nil, err
	}
	return os.Open(f.Name())
}

// UsePoolImage is called once in a dedicated child before serving requests.
// The caller keeps the file open until after the last request.
func UsePoolImage(f *os.File) error {
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != wasm2go.InitialMemoryBytes {
		return fmt.Errorf("invalid FPM runtime image")
	}
	processData.pool = f
	return nil
}
