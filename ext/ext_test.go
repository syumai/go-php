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

func TestZendRegistration(t *testing.T) {
	m := &fakeModule{names: "@Demo|1.2|DEMO=42,NEG=-1\x00Echo_Binary\x00Demo::scale\x00Demo::join\x00"}
	old := &fakeModule{names: "old_call\x00"}
	set, err := OpenZend([]Factory{func() Module { return m }, func() Module { return old }})
	if err != nil {
		t.Fatal(err)
	}
	defer set.Close()
	if got := set.Manifest(); got != "demo|1.2|Echo_Binary|DEMO=42,NEG=-1|Demo:scale,join" {
		t.Fatal(got)
	}
	code := []byte(set.Prelude())
	if !bytes.Contains(code, []byte("function old_call(")) || bytes.Contains(code, []byte("function echo_binary(")) {
		t.Fatal(string(code))
	}
	if got, err := set.Call("ECHO_BINARY", []string{"/wAB"}); err != nil || got != "/wAB" {
		t.Fatal(got, err)
	}
}

func TestRejectMalformedRegistration(t *testing.T) {
	for _, data := range []string{
		"@demo|1|bad\x00x\x00", "@demo|1|X=2147483648\x00x\x00", "@demo|1|X=1,X=2\x00x\x00",
		"@demo|1|\x00Demo::foo;bad\x00", "@demo|1|\x00x\x00X\x00", "@demo|1|\x00Demo::foo\x00demo::bar\x00",
		"@demo|1|\x00__gphp_native\x00", "@demo|1\nother|\x00x\x00",
	} {
		m := &fakeModule{names: data}
		if _, err := OpenZend([]Factory{func() Module { return m }}); err == nil || !m.closed {
			t.Errorf("accepted %q or leaked module", data)
		}
	}
}
