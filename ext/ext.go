package ext

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Module belongs to one PHP interpreter. Index -1 lists the function names.
type Module interface {
	Invoke(index int32, input, output []byte) int32
	Close()
}

// Factory creates an isolated module instance for one PHP request.
type Factory func() Module

// Set is a request's extension table.
type Set struct {
	modules []Module
	entries map[string]entry
}
type entry struct {
	module Module
	index  int32
}

var identifier = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]*$")

// Open validates all function tables before publishing any wrappers.
func Open(factories []Factory) (s *Set, err error) {
	set := &Set{entries: make(map[string]entry)}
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
			return nil, errors.New("nil extension instance")
		}
		set.modules = append(set.modules, m)
		buf := make([]byte, 65536)
		n := m.Invoke(-1, nil, buf)
		if n < 2 || int(n) > len(buf) || buf[n-1] != 0 {
			return nil, errors.New("invalid extension table or unsupported lifecycle hooks")
		}
		for i, b := range bytes.Split(buf[:n-1], []byte{0}) {
			name := strings.ToLower(string(b))
			if !identifier.MatchString(name) || name == "go_call" || strings.HasPrefix(name, "__gphp") {
				return nil, fmt.Errorf("invalid extension function %q", name)
			}
			if _, ok := set.entries[name]; ok {
				return nil, fmt.Errorf("duplicate extension function %s", name)
			}
			set.entries[name] = entry{m, int32(i)}
		}
	}
	return set, nil
}

// Close releases all per-request module state.
func (s *Set) Close() {
	for _, m := range s.modules {
		m.Close()
	}
	s.modules = nil
	s.entries = nil
}

// Prelude declares binary-safe wrappers for the request's functions.
func (s *Set) Prelude() string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.entries)) {
		fmt.Fprintf(&b, `function %s(...$args) {
    $input=[];
    foreach ($args as $arg) {
        if (!is_string($arg) && !is_int($arg)) throw new TypeError("Expected string or integer");
        $input[]=base64_encode((string)$arg);
    }
    $r=__gphp_extension('%s',$input);
    return is_string($r) ? base64_decode($r,true) : $r;
}
`, name, name)
	}
	return b.String()
}

// Call checks data again because the guest can bypass the PHP wrappers.
func (s *Set) Call(name string, args []string) (any, error) {
	e, ok := s.entries[name]
	if !ok || len(args) > 32 {
		return nil, errors.New("invalid extension call")
	}
	var in []byte
	for _, a := range args {
		if len(a) > base64.StdEncoding.EncodedLen(65536) {
			return nil, errors.New("extension argument too large")
		}
		b, err := base64.StdEncoding.DecodeString(a)
		if err != nil || len(in)+5+len(b) > 65536 {
			return nil, errors.New("invalid extension argument or frame too large")
		}
		in = binary.LittleEndian.AppendUint32(in, uint32(len(b)))
		in = append(in, b...)
		in = append(in, 0)
	}
	out := make([]byte, 65536)
	n := e.module.Invoke(e.index, in, out)
	if n < 1 || int(n) > len(out) {
		return nil, fmt.Errorf("%s: invalid arguments or extension failure", name)
	}
	switch out[0] {
	case 's':
		return base64.StdEncoding.EncodeToString(out[1:n]), nil
	case 'i':
		return strconv.ParseInt(string(out[1:n]), 10, 64)
	case 't', 'f':
		return out[0] == 't', nil
	case 'n':
		return nil, nil
	}
	return nil, errors.New("invalid extension result")
}
