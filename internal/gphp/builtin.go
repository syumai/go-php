package gphp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/syumai/go-php/internal/app"
)

// These modules use PHP-owned zvals, handlers or request hooks. Their original
// C implementations live in the guest, with registration selected at startup.
var builtinPackages = map[string]string{
	"igbinary": "3.2.17RC1", "msgpack": "3.0.1", "ds": "2.0.0",
	"redis": "6.4.0", "brotli": "0.21.1", "timezonedb": "2026.6",
}

func builtinPackage(source string) (string, error) {
	key, version, pinned := strings.Cut(source, "@")
	if !strings.HasPrefix(key, "pecl:") {
		return "", nil
	}
	name := strings.ToLower(strings.TrimPrefix(key, "pecl:"))
	want, ok := builtinPackages[name]
	if !ok {
		return "", nil
	}
	if pinned && version != want {
		return "", fmt.Errorf("%s: supported version is %s", key, want)
	}
	return name, nil
}

func selectExtensions(spec *app.Spec) error {
	var native []string
	for _, source := range spec.ExtensionPaths {
		name, err := builtinPackage(source)
		if err != nil {
			return err
		}
		if !packageSpec(source) && filepath.Ext(source) != ".c" {
			data, err := os.ReadFile(filepath.Join(source, "gphp-extension.json"))
			if err != nil {
				return err
			}
			var info extensionInfo
			if json.Unmarshal(data, &info) != nil {
				return fmt.Errorf("invalid gphp extension %s", source)
			}
			if info.Mode == "builtin" || info.Mode == "zend" {
				name, err = builtinPackage("pecl:" + info.Package)
				if err != nil || name == "" || (info.ABI != 2 && info.ABI != 3) || info.Package != name+"@"+builtinPackages[name] {
					return fmt.Errorf("invalid built-in extension %s", source)
				}
			}
		}
		if name == "" {
			native = append(native, source)
			continue
		}
		if slices.Contains(spec.Builtins, name) {
			return fmt.Errorf("duplicate extension %s", name)
		}
		spec.Builtins = append(spec.Builtins, name)
	}
	spec.ExtensionPaths = native
	return nil
}
