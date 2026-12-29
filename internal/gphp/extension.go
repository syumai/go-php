package gphp

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/syumai/go-php/ext"
	"github.com/syumai/go-php/internal/app"
)

//go:embed adapters/*.txt adapters/*.h
var adapters embed.FS

type extensionInfo struct {
	ABI          int
	Mode, Target string
	Libc         string `json:",omitempty"`
	Package      string `json:",omitempty"`
}

func extensionCmd(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "list" {
		for _, key := range slices.Sorted(maps.Keys(nativeReleases)) {
			fmt.Printf("%s@%s\tnative (link/load)\n", key, nativeReleases[key].version)
		}
		for _, key := range slices.Sorted(maps.Keys(builtinPackages)) {
			fmt.Printf("pecl:%s@%s\tbuilt-in (guest)\n", key, builtinPackages[key])
		}
		return nil
	}
	if len(args) == 2 && args[0] == "sdk" {
		return ext.WriteSDK(args[1])
	}
	if len(args) < 1 || args[0] != "build" {
		return fmt.Errorf("expected ext list, ext sdk DIR or ext build [-I include] [-o DIR] file.c|package [library.a ...]")
	}
	f := flag.NewFlagSet("ext build", flag.ContinueOnError)
	var include []string
	f.Func("I", "additional header directory (repeatable)", func(s string) error {
		dir, err := filepath.Abs(s)
		if err != nil {
			return err
		}
		include = append(include, dir)
		return nil
	})
	out := f.String("o", "", "new directory for the extension package")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() == 0 {
		return fmt.Errorf("missing C source or extension package")
	}
	sources := f.Args()
	if !packageSpec(sources[0]) {
		if stat, err := os.Stat(sources[0]); err == nil && stat.IsDir() {
			path, err := localPackage(sources[0])
			if err != nil {
				return err
			}
			sources[0] = path
		}
	}
	guest, err := builtinPackage(sources[0])
	if err != nil {
		return err
	}
	if guest != "" && *out == "" {
		*out = guest + ".gphpext"
	}
	if packageSpec(sources[0]) && *out == "" {
		r, err := lookupRelease(sources[0])
		if err != nil {
			return err
		}
		*out = r.name + ".gphpext"
	}
	if *out == "" {
		*out = strings.TrimSuffix(filepath.Base(sources[0]), ".c") + ".gphpext"
	}
	if _, err := os.Lstat(*out); !os.IsNotExist(err) {
		return fmt.Errorf("extension output must be a new directory: %s", *out)
	}
	dir, err := os.MkdirTemp(filepath.Dir(*out), ".gphp-ext-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if guest != "" {
		if len(sources) != 1 || len(include) != 0 {
			return fmt.Errorf("built-in modules do not accept extra archives or headers")
		}
		info := extensionInfo{ABI: 3, Mode: "builtin", Package: guest + "@" + builtinPackages[guest]}
		data, err := json.Marshal(info)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(dir, "gphp-extension.json"), data, 0644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "gphp: selected %s (built-in module)\n", info.Package)
	} else if err := compileExtension(ctx, sources, dir, include...); err != nil {
		return err
	}
	return os.Rename(dir, *out)
}

func runTool(ctx context.Context, dir, tool string, args ...string) error {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", tool, err)
	}
	return nil
}

func extensionMode() (string, error) {
	mode := os.Getenv("GPHPNATIVE")
	if mode != "" && mode != "link" && mode != "load" {
		return "", fmt.Errorf("GPHPNATIVE=%s: want link or load", mode)
	}
	if mode == "" {
		return "link", nil
	}
	return mode, nil
}

func compileExtension(ctx context.Context, sources []string, dst string, include ...string) error {
	mode, err := extensionMode()
	if err != nil {
		return err
	}
	libc, err := nativeABI(ctx)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "gphp-sdk-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := ext.WriteSDK(work); err != nil {
		return err
	}
	var pkg nativeRelease
	var cache string
	if packageSpec(sources[0]) {
		if len(sources) != 1 || len(include) != 0 {
			return fmt.Errorf("package builds do not accept extra archives or headers")
		}
		pkg, err = lookupRelease(sources[0])
		if err != nil {
			return err
		}
		cache, _ = packageCache(ctx, work, mode, pkg.digest+libc)
		if cache != "" {
			if fi, err := os.Stat(cache); err == nil && fi.IsDir() {
				return os.CopyFS(dst, os.DirFS(cache))
			}
		}
		if err = pkg.prepare(ctx, work, dst); err != nil {
			return err
		}
		sources = []string{filepath.Join(work, pkg.name+".c")}
	}
	src, err := filepath.Abs(sources[0])
	if err != nil {
		return err
	}
	if filepath.Ext(src) != ".c" {
		return fmt.Errorf("expected a .c extension source")
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	symbol := fmt.Sprintf("gphp_entry_%x", sha256.Sum256(data))
	code := append(data, []byte("\n#include \"entry.c\"\n")...)
	if err := os.WriteFile(filepath.Join(work, "unit.c"), code, 0600); err != nil {
		return err
	}
	args := []string{"-O2", "-Iinclude", "-iquote", filepath.Dir(src), "-DCOMPILE_DL_" + strings.ToUpper(strings.TrimSuffix(filepath.Base(src), ".c")), "-DGPHP_ENTRY=" + symbol, "unit.c"}
	if pkg.name != "" {
		args = append(args, "-include", "package.h")
		if pkg.name == "uuid" {
			args = append(args, "-DHAVE_UUID=1")
		}
	}
	for _, inc := range include {
		args = append(args, "-I", inc)
	}
	var archives []string
	for _, lib := range sources[1:] {
		path, err := filepath.Abs(lib)
		if err != nil {
			return err
		}
		if filepath.Ext(path) != ".a" {
			return fmt.Errorf("expected static archive %s", lib)
		}
		archives = append(archives, path)
	}
	dst, err = filepath.Abs(dst)
	if err != nil {
		return err
	}
	info := extensionInfo{ABI: 3, Mode: mode, Libc: libc}
	if pkg.name != "" {
		info.Package = pkg.name + "@" + pkg.version
	}
	info.Target = runtime.GOOS + "/" + runtime.GOARCH
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return fmt.Errorf("unsupported native extension target %s", info.Target)
	}
	cc := compiler()
	args = append(args, "-fPIC", "-fvisibility=hidden")
	if pkg.name == "stem" {
		for _, name := range []string{"api", "utilities", "porter"} {
			if err := runTool(ctx, work, cc, "-fPIC", "-fvisibility=hidden", "-O2", "-c", name+".c", "-o", name+".o"); err != nil {
				return err
			}
			archives = append(archives, name+".o")
		}
	}
	if pkg.name == "lzf" {
		args = append(args, "-Ilib")
		for _, name := range []string{"lzf_c", "lzf_d"} {
			if err := runTool(ctx, work, cc, "-fPIC", "-fvisibility=hidden", "-O2", "-DINIT_HTAB=1", "-DSTRICT_ALIGN=1", "-c", "lib/"+name+".c", "-o", name+".o"); err != nil {
				return err
			}
			archives = append(archives, name+".o")
		}
	}
	if pkg.name == "base58" {
		args = append(args, "-DHAVE_BASE58=1")
		if err := runTool(ctx, work, cc, "-O2", "-fPIC", "-fvisibility=hidden", "-c", "lib/libbase58.c", "-o", "libbase58.o"); err != nil {
			return err
		}
		archives = append(archives, "libbase58.o")
	}
	libuuid := pkg.name == "uuid" && runtime.GOOS == "linux"
	if mode == "load" {
		args = append(args, archives...)
		if pkg.name == "base58" && runtime.GOOS == "linux" {
			args = append(args, "-lm")
		}
		if libuuid {
			args = append(args, "-luuid")
		}
		args = append(args, "-shared", "-o", filepath.Join(dst, "module.so"))
	} else {
		args = append(args, "-c", "-o", "raw.o")
	}
	if err := runTool(ctx, work, cc, args...); err != nil {
		return err
	}
	if mode == "link" {
		obj := filepath.Join(dst, "module.o")
		if runtime.GOOS == "darwin" {
			err = runTool(ctx, work, "ld", append([]string{"-r", "-exported_symbol", "_" + symbol, "-o", obj, "raw.o"}, archives...)...)
		} else {
			if err := runTool(ctx, work, "ld", append([]string{"-r", "-o", "merged.o", "raw.o"}, archives...)...); err != nil {
				return err
			}
			err = runTool(ctx, work, "objcopy", "--keep-global-symbol="+symbol, "merged.o", obj)
		}
		if err != nil {
			return err
		}
	}
	adapter, err := adapters.ReadFile("adapters/" + mode + ".txt")
	if err != nil {
		return err
	}
	if pkg.name == "base58" && mode == "link" && runtime.GOOS == "linux" {
		adapter = []byte(strings.Replace(string(adapter), "${SRCDIR}/module.o", "${SRCDIR}/module.o -lm", 1))
	}
	if libuuid && mode == "link" {
		adapter = []byte(strings.Replace(string(adapter), "${SRCDIR}/module.o", "${SRCDIR}/module.o -luuid", 1))
	}
	b, err := format.Source([]byte(strings.ReplaceAll(string(adapter), "GPHP_ENTRY", symbol)))
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dst, "adapter.go"), b, 0644); err != nil {
		return err
	}
	manifest, err := json.Marshal(info)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dst, "gphp-extension.json"), manifest, 0644); err != nil {
		return err
	}
	publishPackage(dst, cache)
	return nil
}

// Only explicitly selected, trusted build inputs become Go imports.
func attachExtensions(ctx context.Context, temp string, spec app.Spec, mod []byte, env []string) ([]byte, string, error) {
	cgo := "0"
	if len(env) > 0 && len(spec.ExtensionPaths) > 0 {
		return nil, "", fmt.Errorf("scratch images do not support native extensions")
	}
	var imports, factories strings.Builder
	imports.WriteString("package main\nimport (\n\"github.com/syumai/go-php/ext\"\n")
	factories.WriteString("var extensions=[]ext.Factory{\n")
	for _, name := range spec.Builtins {
		fmt.Fprintf(&factories, "ext.Builtin(%q),\n", name)
	}
	load := false
	packages := map[string]bool{}
	for i, source := range spec.ExtensionPaths {
		name := fmt.Sprintf("ext%d", i)
		dst := filepath.Join(temp, name)
		if packageSpec(source) || filepath.Ext(source) == ".c" {
			if err := os.Mkdir(dst, 0700); err != nil {
				return nil, "", err
			}
			if err := compileExtension(ctx, []string{source}, dst); err != nil {
				return nil, "", err
			}
		} else {
			if _, err := os.Stat(filepath.Join(source, "gphp-extension.json")); err != nil {
				return nil, "", err
			}
			if err := os.CopyFS(dst, os.DirFS(source)); err != nil {
				return nil, "", err
			}
		}
		data, err := os.ReadFile(filepath.Join(dst, "gphp-extension.json"))
		if err != nil {
			return nil, "", err
		}
		var info extensionInfo
		if json.Unmarshal(data, &info) != nil {
			return nil, "", fmt.Errorf("invalid gphp extension %s", source)
		}
		if info.Package != "" {
			if packages[info.Package] {
				return nil, "", fmt.Errorf("duplicate extension package %s", info.Package)
			}
			packages[info.Package] = true
			if _, err := os.Stat(filepath.Join(dst, "THIRD_PARTY_NOTICES")); err != nil {
				return nil, "", err
			}
		}
		switch info.Mode {
		case "link":
			cgo = "1"
		case "load":
			load = true
		default:
			return nil, "", fmt.Errorf("unsupported extension backend %q, expected link or load", info.Mode)
		}
		if info.ABI != 3 {
			return nil, "", fmt.Errorf("rebuild %s with gphp ext build (SDK v3)", source)
		}
		if info.Target != nativeTarget() {
			return nil, "", fmt.Errorf("%s requires %s", source, info.Target)
		}
		if info.Libc != "" && runtime.GOOS == "linux" {
			libc, err := nativeABI(ctx)
			if err != nil {
				return nil, "", err
			}
			if libc != info.Libc {
				return nil, "", fmt.Errorf("%s requires %s, got %s", source, info.Libc, libc)
			}
		}
		fmt.Fprintf(&imports, "%s %q\n", name, module+"/gphpbuild/"+name)
		fmt.Fprintf(&factories, "%s.Open,\n", name)
	}
	if load {
		mod = append(mod, []byte("\nrequire github.com/ebitengine/purego v0.11.3\n")...)
	}
	return mod, cgo, os.WriteFile(filepath.Join(temp, "extensions.go"), []byte(imports.String()+")\n"+factories.String()+"}\n"), 0600)
}

func runExtensions(ctx context.Context, root string, spec app.Spec, args []string) (int, error) {
	temp, err := os.MkdirTemp("", "gphp-run-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(temp)
	spec.DiskRoot = root
	exe := filepath.Join(temp, "run")
	if err = build(ctx, root, exe, spec); err != nil {
		return 1, err
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if spec.FastCGI {
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGUSR2)
		defer close(signals)
		defer signal.Stop(signals)
		if err := cmd.Start(); err != nil {
			return 1, err
		}
		go func() {
			for sig := range signals {
				cmd.Process.Signal(sig)
			}
		}()
		return 0, cmd.Wait()
	}
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}
