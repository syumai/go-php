package ext

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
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
	modules                           []Module
	manifest                          []string
	modulesByName, constants, classes map[string]bool
	entries                           map[string]entry
}
type entry struct {
	module   Module
	index    int32
	internal bool
}

var identifier = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]*$")

// Open validates all function tables before publishing any wrappers.
func Open(factories []Factory) (s *Set, err error) {
	return open(factories, false)
}

// OpenZend publishes SDK v2 modules through the Zend registration bridge.
// Legacy modules retain their original PHP wrappers.
func OpenZend(factories []Factory) (*Set, error) { return open(factories, true) }

func open(factories []Factory, zend bool) (s *Set, err error) {
	set := &Set{entries: make(map[string]entry), modulesByName: map[string]bool{}, constants: map[string]bool{}, classes: map[string]bool{}}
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
		table := strings.Split(string(buf[:n-1]), "\x00")
		if header, ok := strings.CutPrefix(table[0], "@"); ok {
			table = table[1:]
			if zend {
				if err := set.register(m, header, table); err != nil {
					return nil, err
				}
				continue
			}
		}
		for i, name := range table {
			if !identifier.MatchString(name) {
				return nil, fmt.Errorf("invalid legacy function %q (static methods require the Zend SDK runtime)", name)
			}
			if err := set.add(m, i, name, false); err != nil {
				return nil, err
			}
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
	b.WriteString(`function __gphp_native($name,...$args) {
    $input=[];
    foreach ($args as $arg) {
        if (!is_scalar($arg)) throw new TypeError("Expected a scalar argument");
        $input[]=base64_encode((string)$arg);
    }
    $r=__gphp_extension($name,$input);
    if (is_object($r) && isset($r->decimal)) return (float)$r->decimal;
    if (is_object($r)) throw new ValueError($name."(): ".base64_decode($r->error,true));
    return is_string($r) ? base64_decode($r,true) : $r;
}
`)
	for _, name := range s.wrappers() {
		fmt.Fprintf(&b, "function %s(...$args) {return __gphp_native('%s', ...$args); }\n", name, name)
	}
	return b.String()
}

// Call checks data again because the guest can bypass the PHP wrappers.
func (s *Set) Call(name string, args []string) (any, error) {
	e, ok := s.entries[strings.ToLower(name)]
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
	case 'V':
		return map[string]string{"error": base64.StdEncoding.EncodeToString(out[1:n])}, nil
	case 'd':
		value := string(out[1:n])
		if _, err := strconv.ParseFloat(value, 64); err != nil {
			return nil, err
		}
		// A whole-valued float would become a PHP integer after JSON decoding.
		return map[string]string{"decimal": value}, nil
	case 'i':
		return strconv.ParseInt(string(out[1:n]), 10, 64)
	case 't', 'f':
		return out[0] == 't', nil
	case 'n':
		return nil, nil
	}
	return nil, errors.New("invalid extension result")
}
