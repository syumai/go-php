package ext

import (
	"encoding/binary"
	"fmt"
	"regexp"
	"strings"
)

// Module belongs to one PHP interpreter. Index -1 lists the entry table in
// frame. Other indices borrow the live wasm32 memory and a frame within it
// for this call only. Do not retain either slice or reenter the interpreter.
type Module interface {
	Invoke(index int32, memory, frame []byte) int32
	Close()
}

type Factory func() Module

type builtin string

func (builtin) Close()                             {}
func (builtin) Invoke(int32, []byte, []byte) int32 { return -1 }

// Builtin selects an optional module already linked into the interpreter.
func Builtin(name string) Factory { return func() Module { return builtin(name) } }

type Set struct {
	modules                           []Module
	builtins, manifest                []string
	modulesByName, constants, classes map[string]bool
	entries                           map[string]entry
}
type entry struct {
	module Module
	index  int32
}

var identifier = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]*$")

func Open(factories []Factory) (s *Set, err error) {
	set := &Set{entries: map[string]entry{}, modulesByName: map[string]bool{}, constants: map[string]bool{}, classes: map[string]bool{}}
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("extension initialization: %v", x)
		}
		if err != nil {
			set.Close()
		}
	}()
	for _, factory := range factories {
		m := factory()
		if m == nil {
			return nil, fmt.Errorf("nil extension module")
		}
		if b, ok := m.(builtin); ok {
			name := strings.ToLower(string(b))
			if !identifier.MatchString(name) || set.modulesByName[name] {
				return nil, fmt.Errorf("invalid or duplicate built-in extension %q", name)
			}
			set.modulesByName[name] = true
			set.builtins = append(set.builtins, name)
			continue
		}
		set.modules = append(set.modules, m)
		buf := make([]byte, 65536)
		n := m.Invoke(-1, nil, buf)
		if n < 2 || n > int32(len(buf)) || buf[n-1] != 0 || buf[0] != '!' {
			return nil, fmt.Errorf("invalid extension table, rebuild with gphp ext build (SDK v3)")
		}
		table := strings.Split(string(buf[1:n-1]), "\x00")
		if err := set.register(m, table[0], table[1:]); err != nil {
			return nil, err
		}
	}
	return set, nil
}

func (s *Set) Close() {
	for _, m := range s.modules {
		m.Close()
	}
	s.modules = nil
	s.entries = nil
}
func (s *Set) Builtins() string { return strings.Join(s.builtins, ",") }

// Invoke is the synchronous gphp.invoke import. No PHP code runs while the
// adapter holds pointers, so memory cannot grow or relocate during a call.
func (s *Set) Invoke(memory []byte, offset uint32) int32 {
	const frameSize = 7 * 4
	if offset%4 != 0 || offset == 0 || uint64(offset)+frameSize > uint64(len(memory)) {
		return -1
	}
	frame := memory[offset:][:frameSize:frameSize]
	ptr := binary.LittleEndian.Uint32(frame)
	size := binary.LittleEndian.Uint32(frame[4:])
	if size == 0 || uint64(ptr)+uint64(size) > uint64(len(memory)) {
		return -1
	}
	e, ok := s.entries[strings.ToLower(string(memory[ptr:][:size]))]
	if !ok {
		return -1
	}
	return e.module.Invoke(e.index, memory, frame)
}
