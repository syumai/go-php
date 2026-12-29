package internal

import (
	"os"
	"testing"

	"github.com/syumai/phpwasm2go/base"
)

func TestPrivateDataMappings(t *testing.T) {
	t.Setenv("GO_PHP_NO_SHARED_IMAGE", "")
	var template dataTemplate
	open := func() *Reactor {
		r := &Reactor{wasi: base.NewWASI(base.WASIConfig{})}
		r.module = &Module{g: template.newModule(r.wasi, &r.mapping, defaultMemoryLimit)}
		t.Cleanup(r.Release)
		return r
	}
	first := open()
	if first.mapping.memory != nil || template.image != nil {
		t.Fatal("one-shot execution initialized the image")
	}
	first.Release()
	seed := open()
	if err := template.image.Err(); err != nil {
		t.Skip(err)
	}
	// Mutations after publication must never appear in the template.
	off := seed.module.g.DataEnd - 1
	initial := seed.module.g.Memory[off]
	seed.module.g.Memory[off]++
	seed.Release()
	a, b := open(), open()
	if a.mapping.memory == nil || b.mapping.memory == nil {
		t.Fatal("no mapping")
	}
	if a.module.g.Memory[off] != initial {
		t.Fatal("seed leaked")
	}
	a.module.g.Memory[off]++
	if b.module.g.Memory[off] != initial {
		t.Fatal("shared writable memory")
	}
	a.Release()
	b.Release()
	t.Setenv("GO_PHP_NO_SHARED_IMAGE", "1")
	if open().mapping.memory != nil {
		t.Fatal("private mode ignored")
	}
}

func TestMemoryLimit(t *testing.T) {
	for _, size := range []uint64{1, 1 << 32, ^uint64(0)} {
		if _, err := MemoryLimit(size); err == nil {
			t.Fatalf("accepted %d", size)
		}
	}
	for _, limit := range []uint64{0, 128 << 20, 320 << 20, 128 << 20} {
		var r Reactor
		if err := r.Open(t.Context(), RequestOptions{MaxMemory: limit}, nil); err != nil {
			t.Fatal(err)
		}
		want := limit
		if want == 0 {
			want = defaultMemoryLimit
		}
		m := r.module.g
		if m.MaxMem != want || base.MemoryGrow(m, int32(want>>16)) != -1 {
			t.Errorf("limit %d got %d", limit, m.MaxMem)
		}
		r.Release()
	}
}

func TestPoolImageShortRead(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "pool")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = f.Write([]byte("poison")); err != nil {
		t.Fatal(err)
	}
	template := dataTemplate{pool: f}
	for i := 0; i < 2; i++ {
		r := &Reactor{wasi: base.NewWASI(base.WASIConfig{})}
		r.module = &Module{g: template.newModule(r.wasi, &r.mapping, defaultMemoryLimit)}
		defer r.Release()
		if r.mapping.memory != nil || string(r.module.g.Memory[:6]) == "poison" || r.module.g.DataEnd == 0 {
			t.Fatal("partial pool image retained")
		}
		r.Release()
	}
}
