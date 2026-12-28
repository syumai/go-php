package gphp

import (
	"archive/zip"
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/syumai/go-php/internal/app"
)

const module = "github.com/syumai/go-php"
const runtimeModule = "github.com/syumai/phpwasm2go"

// This prerelease is a distinct translation of PHP configured with --disable-all.
const coreVersion = "v0.2.1-core.1"
const coreSum = "h1:drhjd2rr2U+qCdSIjcnB+itGCjxHTCsiXAFRtqm1Xv4="

const peclVersion = "v0.2.1-pecl.1"
const peclSum = "h1:/XyOW8FTZIB1Lcp3UuzK+XKxmPjQT2M5u2RtcVFehEg="

type runtimeProfile struct{ version, sum, label string }

var coreProfile = runtimeProfile{coreVersion, coreSum, "Pure Go extensions"}
var peclProfile = runtimeProfile{peclVersion, peclSum, "PECL extensions"}

func moduleFile() ([]byte, error) {
	prefix := "module " + module + "/gphpbuild\n\ngo 1.25.0\n\nrequire " + module + " "
	dir := os.Getenv("GPHP_MODULE_DIR")
	if dir == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Path == module && strings.HasPrefix(info.Main.Version, "v") && !strings.Contains(info.Main.Version, "+dirty") {
			return []byte(prefix + info.Main.Version + "\n"), nil
		}
		_, file, _, _ := runtime.Caller(0)
		dir = filepath.Join(filepath.Dir(file), "../..")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !bytes.HasPrefix(b, []byte("module "+module+"\n")) {
		return nil, fmt.Errorf("set GPHP_MODULE_DIR to a go-php checkout or install gphp with go install %s/cmd/gphp@latest", module)
	}
	return fmt.Appendf(nil, "%sv0.0.0\nreplace %s => %q\n", prefix, module, filepath.ToSlash(dir)), nil
}

func build(root, out string, spec app.Spec, env ...string) error {
	mod, err := moduleFile()
	if err != nil {
		return err
	}
	// Dependency replace directives do not propagate into a generated main module.
	var profile runtimeProfile
	switch {
	case spec.PureGo && spec.PECL:
		return fmt.Errorf("-pecl cannot be combined with -purego")
	case spec.PureGo:
		profile = coreProfile
	case spec.PECL:
		profile = peclProfile
	}
	if profile.version != "" {
		mod = fmt.Appendf(mod, "\nreplace %s => %s %s\n", runtimeModule, runtimeModule, profile.version)
	} else if dir := os.Getenv("GPHP_RUNTIME_DIR"); dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		mod = fmt.Appendf(mod, "\nreplace %s => %q\n", runtimeModule, filepath.ToSlash(abs))
	}
	dest, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if fi, err := os.Lstat(dest); err == nil {
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("invalid output file %s", dest)
		}
		if info, err := buildinfo.ReadFile(dest); err != nil || info.Path != module+"/gphpbuild" {
			return fmt.Errorf("refusing to overwrite %s", dest)
		}
	}
	temp, err := os.MkdirTemp("", "gphp-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	rel, _ := filepath.Rel(root, dest)
	if spec.Entry != "" && filepath.ToSlash(rel) == spec.Entry {
		return fmt.Errorf("cannot replace the entry script")
	}
	mod, cgo, err := attachExtensions(temp, spec, mod, env)
	if err != nil {
		return err
	}
	if spec.DiskRoot != "" {
		if err := os.WriteFile(filepath.Join(temp, "app.zip"), nil, 0600); err != nil {
			return err
		}
	} else if err := pack(root, filepath.ToSlash(rel), filepath.Join(temp, "app.zip"), spec); err != nil {
		return err
	}
	config, err := json.Marshal(spec)
	if err != nil {
		return err
	}
	main := fmt.Sprintf(`package main
import (
 _ "embed"
 "github.com/syumai/go-php/internal/app"
)
//go:embed app.zip
var data string
func main(){ app.Main(data,%q) }
`, config)
	if err := os.WriteFile(filepath.Join(temp, "main.go"), []byte(main), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(temp, "go.mod"), mod, 0600); err != nil {
		return err
	}
	args := []string{"build", "-mod=mod", "-trimpath", "-ldflags=-s -w"}
	if len(spec.ExtensionPaths) > 0 {
		args = append(args, "-tags=gphp_ext")
	}
	if profile.version != "" {
		sum := runtimeModule + " " + profile.version + " " + profile.sum + "\n"
		if err := os.WriteFile(filepath.Join(temp, "go.sum"), []byte(sum), 0600); err != nil {
			return err
		}
	}
	if spec.PureGo {
		args = append(args, "-tags=gphp_purego,purego")
	}
	cmd := exec.Command("go", append(args, "-o", dest, ".")...)
	cmd.Dir = temp
	cmd.Env = append(append(os.Environ(), "GOWORK=off", "CGO_ENABLED="+cgo), env...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func pack(dir, exclude, target string, spec app.Spec) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	var patterns []string
	ignore, err := root.ReadFile(".gphpignore")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for line := range strings.Lines(string(ignore)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, err := path.Match(line, ""); err != nil {
			return fmt.Errorf(".gphpignore: %s: %w", line, err)
		}
		patterns = append(patterns, line)
	}
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()
	archive, err := f.Stat()
	if err != nil {
		return err
	}
	z := zip.NewWriter(f)
	if err := z.SetComment(archiveMarker); err != nil {
		return err
	}
	missing := map[string]bool{}
	if spec.Entry != "" {
		missing[spec.Entry] = true
	}
	for _, name := range spec.Tests {
		missing[name] = true
	}
	err = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if d.IsDir() {
			if _, err := root.Stat(filepath.Join(name, "gphp-extension.json")); err == nil {
				return fs.SkipDir
			}
		}
		if name == exclude || ignored(name, patterns) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			_, err = z.Create(name + "/")
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("cannot package non-regular file %q", name)
		}
		src, err := root.Open(filepath.FromSlash(name))
		if err != nil {
			return err
		}
		defer src.Close()
		info, err := src.Stat()
		if err != nil {
			return err
		}
		if os.SameFile(info, archive) {
			return fmt.Errorf("build directory inside application root: use a narrower -root or move TMPDIR")
		}
		dst, err := z.Create(name)
		if err != nil {
			return err
		}
		delete(missing, name)
		_, err = io.Copy(dst, src)
		return err
	})
	if err != nil {
		return err
	}
	for name := range missing {
		return fmt.Errorf("missing or excluded script %s", name)
	}
	return z.Close()
}

func ignored(name string, patterns []string) bool {
	base := path.Base(name)
	switch base {
	case ".gphpignore", ".git", ".ssh", "node_modules", "auth.json":
		return true
	}
	if strings.HasPrefix(base, ".env") || strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") {
		return true
	}
	for _, pattern := range patterns {
		if ok, _ := path.Match(pattern, name); ok {
			return true
		}
	}
	return false
}
