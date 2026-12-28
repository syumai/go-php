package ext

import (
	"bytes"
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
	if index == 0 && bytes.Equal(in, []byte{3, 0, 0, 0, 0xff, 0, 1, 0}) {
		return int32(copy(out, []byte{'s', 0xff, 0, 1}))
	}
	if index == 1 {
		return 65537
	}
	return -1
}

func TestTable(t *testing.T) {
	m := &fakeModule{names: "Echo_Binary\x00broken\x00"}
	set, err := Open([]Factory{func() Module { return m }})
	if err != nil {
		t.Fatal(err)
	}
	got, err := set.Call("echo_binary", []string{"/wAB"})
	if err != nil || got != "/wAB" {
		t.Fatalf("%v %v", got, err)
	}
	for _, bad := range []struct {
		name string
		args []string
	}{
		{"broken", nil}, {"unknown", nil}, {"echo_binary", []string{"!"}}, {"echo_binary", make([]string, 33)},
	} {
		if _, err := set.Call(bad.name, bad.args); err == nil {
			t.Fatalf("accepted %q", bad.name)
		}
	}
	set.Close()
	if !m.closed {
		t.Fatal("instance leaked")
	}
}

func TestRejectBadModules(t *testing.T) {
	for _, name := range []string{"valid\x00", "unclosed", "bad-name\x00", "go_call\x00", "__gphp_extension\x00", "\x00"} {
		a := &fakeModule{names: "VALID\x00"}
		b := &fakeModule{names: name}
		if _, err := Open([]Factory{func() Module { return a }, func() Module { return b }}); err == nil || !a.closed || !b.closed {
			t.Fatalf("invalid table %q: %v", name, err)
		}
	}
}
