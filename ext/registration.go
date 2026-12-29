package ext

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var version = regexp.MustCompile(`^[0-9A-Za-z._+-]+$`)

// register turns the SDK entry table into a guest manifest. Validate every
// field before joining it with the delimiters understood by Zend.
func (s *Set) register(m Module, header string, symbols []string) error {
	fields := strings.Split(header, "|")
	if len(fields) != 3 || !identifier.MatchString(fields[0]) || !version.MatchString(fields[1]) {
		return fmt.Errorf("invalid SDK module name or version")
	}
	name := strings.ToLower(fields[0])
	if s.modulesByName[name] {
		return fmt.Errorf("duplicate SDK module %s", name)
	}
	s.modulesByName[name] = true
	if fields[2] != "" {
		for _, constant := range strings.Split(fields[2], ",") {
			key, val, _ := strings.Cut(constant, "=")
			if _, err := strconv.ParseInt(val, 10, 32); err != nil || !identifier.MatchString(key) || s.constants[key] {
				return fmt.Errorf("invalid or duplicate SDK constant %q", key)
			}
			s.constants[key] = true
		}
	}
	var functions, classes []string
	methods := map[string][]string{}
	for i, raw := range symbols {
		symbol, refs, annotated := strings.Cut(raw, "~")
		if annotated {
			mask, err := strconv.ParseUint(refs, 16, 32)
			if err != nil || mask == 0 || strconv.FormatUint(mask, 16) != refs {
				return fmt.Errorf("invalid reference mask %q", refs)
			}
		}
		class, method, scoped := strings.Cut(symbol, "::")
		if !identifier.MatchString(class) || (scoped && !identifier.MatchString(method)) {
			return fmt.Errorf("invalid SDK symbol %q", symbol)
		}
		if scoped {
			if methods[class] == nil {
				key := strings.ToLower(class)
				if s.classes[key] {
					return fmt.Errorf("duplicate SDK class %s", class)
				}
				s.classes[key] = true
				classes = append(classes, class)
			}
			methods[class] = append(methods[class], strings.TrimPrefix(raw, class+"::"))
		} else {
			functions = append(functions, raw)
		}
		if err := s.add(m, i, symbol); err != nil {
			return err
		}
	}
	for i, cls := range classes {
		classes[i] = cls + ":" + strings.Join(methods[cls], ",")
	}
	s.manifest = append(s.manifest, strings.Join([]string{name, fields[1], strings.Join(functions, ","), fields[2], strings.Join(classes, ";")}, "|"))
	return nil
}

func (s *Set) add(m Module, i int, symbol string) error {
	key := strings.ToLower(symbol)
	if key == "go_call" || strings.HasPrefix(key, "__gphp") {
		return fmt.Errorf("invalid extension function %s", symbol)
	}
	if _, ok := s.entries[key]; ok {
		return fmt.Errorf("duplicate extension function %s", symbol)
	}
	s.entries[key] = entry{m, int32(i)}
	return nil
}

// Manifest describes only native modules registered by the extension runtime.
func (s *Set) Manifest() string { return strings.Join(s.manifest, "\n") }
