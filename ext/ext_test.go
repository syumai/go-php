package ext

import (
	"encoding/binary"
	"testing"
)

type fakeModule struct {
	names  string
	closed bool
}

func (m *fakeModule) Close() { m.closed = true }
func (m *fakeModule) Invoke(index int32, in, out []byte) int32 {
	if index < 0 {
		return int32(copy(out, m.names))
	}
	if index == 0 && len(out) == 28 && &out[0] == &in[4] {
		in[64] = 42
		return 0
	}
	return -1
}

func TestLinearMemory(t *testing.T) {
	m := &fakeModule{names: "!Demo|1.2|DEMO=42,NEG=-1\x00Echo_Binary~1\x00Demo::scale\x00Demo::join\x00"}
	set, err := Open([]Factory{Builtin("ds"), func() Module { return m }})
	if err != nil {
		t.Fatal(err)
	}
	if set.Builtins() != "ds" || set.Manifest() != "demo|1.2|Echo_Binary~1|DEMO=42,NEG=-1|Demo:scale,join" {
		t.Fatal(set.Manifest())
	}
	mem := make([]byte, 72)
	binary.LittleEndian.PutUint32(mem[4:], 32)
	binary.LittleEndian.PutUint32(mem[8:], uint32(copy(mem[32:], "echo_binary")))
	if set.Invoke(mem, 4) != 0 || mem[64] != 42 {
		t.Fatal("not a live frame")
	}
	for _, offset := range []uint32{0, 1, 48, 0xffffffff} {
		if set.Invoke(mem, offset) != -1 {
			t.Fatal(offset)
		}
	}
	binary.LittleEndian.PutUint32(mem[4:], 0xffffffff)
	if set.Invoke(mem, 4) != -1 {
		t.Fatal("out of bounds name")
	}
	set.Close()
	if !m.closed {
		t.Fatal("not closed")
	}
}
func TestInvalidBuiltin(t *testing.T) {
	for _, b := range []string{"", "ds,redis", "DS"} {
		if _, err := Open([]Factory{Builtin("ds"), Builtin(b)}); err == nil {
			t.Fatal(b)
		}
	}
}

func TestRejectMalformedRegistration(t *testing.T) {
	for _, data := range []string{
		"!demo|1|\x00x~100000000\x00", "!demo|1|\x00x~0\x00", "!demo|1|bad\x00x\x00", "!demo|1|X=2147483648\x00x\x00", "!demo|1|X=1,X=2\x00x\x00",
		"!demo|1|\x00Demo::foo;bad\x00", "!demo|1|\x00x\x00X\x00", "!demo|1|\x00Demo::foo\x00demo::bar\x00",
		"!demo|1|\x00__gphp_native\x00", "!demo|1\nother|\x00x\x00",
	} {
		m := &fakeModule{names: data}
		if _, err := Open([]Factory{func() Module { return m }}); err == nil || !m.closed {
			t.Errorf("accepted %q or leaked module", data)
		}
	}
}
