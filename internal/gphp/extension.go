package gphp

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/syumai/go-php/ext"
	"github.com/syumai/go-php/internal/app"
)

//go:embed adapters/*.txt
var adapters embed.FS

type extensionInfo struct {
	ABI          int
	Mode, Target string
}

func extensionCmd(ctx context.Context, args []string) error {
	if len(args) == 2 && args[0] == "sdk" {
		return ext.WriteSDK(args[1])
	}
	if len(args) < 1 || args[0] != "build" {
		return fmt.Errorf("expected ext sdk DIR or ext build [-wasm] [-I include] [-o DIR] file.c [library.a ...]")
	}
	f := flag.NewFlagSet("ext build", flag.ContinueOnError)
	wasm := f.Bool("wasm", false, "compile a standalone WASI extension with wasm2go")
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
		return fmt.Errorf("missing C source")
	}
	if *out == "" {
		*out = strings.TrimSuffix(filepath.Base(f.Arg(0)), ".c") + ".gphpext"
	}
	if _, err := os.Lstat(*out); !os.IsNotExist(err) {
		return fmt.Errorf("extension output must be a new directory: %s", *out)
	}
	dir, err := os.MkdirTemp(filepath.Dir(*out), ".gphp-ext-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := compileExtension(ctx, f.Args(), dir, *wasm, include...); err != nil {
		return err
	}
	return os.Rename(dir, *out)
}

func runTool(ctx context.Context, dir, tool string, args ...string) error {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	var report strings.Builder
	if tool == "go" {
		// wasm2go emits a full optimization report for every successful build.
		cmd.Stdout, cmd.Stderr = &report, &report
		// The generator runs on the host even during a cross-build.
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	}
	if err := cmd.Run(); err != nil {
		fmt.Fprint(os.Stderr, report.String())
		return fmt.Errorf("%s: %w", tool, err)
	}
	return nil
}

func extensionMode(wasm bool) (string, error) {
	mode := os.Getenv("GPHPNATIVE")
	if mode != "" && mode != "link" && mode != "load" {
		return "", fmt.Errorf("GPHPNATIVE=%s: want link or load. Use gphp ext build -wasm for WASI", mode)
	}
	if wasm {
		return "wasm", nil
	}
	if mode == "" {
		return "link", nil
	}
	return mode, nil
}

func compileExtension(ctx context.Context, sources []string, dst string, wasm bool, include ...string) error {
	mode, err := extensionMode(wasm)
	if err != nil {
		return err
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
	work, err := os.MkdirTemp("", "gphp-sdk-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := ext.WriteSDK(work); err != nil {
		return err
	}
	symbol := fmt.Sprintf("gphp_entry_%x", sha256.Sum256(data))
	code := append(data, []byte("\n#include \"entry.c\"\n")...)
	if err := os.WriteFile(filepath.Join(work, "unit.c"), code, 0600); err != nil {
		return err
	}
	args := []string{"-O2", "-Iinclude", "-iquote", filepath.Dir(src), "-DCOMPILE_DL_" + strings.ToUpper(strings.TrimSuffix(filepath.Base(src), ".c")), "-DGPHP_ENTRY=" + symbol, "unit.c"}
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
	info := extensionInfo{ABI: 1, Mode: mode}
	if mode != "link" {
		args = append(args, archives...)
	}
	if mode == "wasm" {
		sdk := os.Getenv("WASI_SDK_PATH")
		if sdk == "" {
			return fmt.Errorf("set WASI_SDK_PATH to a WASI SDK installation")
		}
		clang, err := filepath.Abs(filepath.Join(sdk, "bin", "clang"))
		if err != nil {
			return err
		}
		args = append(args, "-mexec-model=reactor", "-Wl,--export=ginput,--export=goutput,--export=ginvoke,--max-memory=16777216,-z,stack-size=1048576", "-o", "module.wasm")
		if err := runTool(ctx, work, clang, args...); err != nil {
			return err
		}
		if err := runTool(ctx, work, "go", "run", "github.com/goccy/wasm2go/cmd/wasm2go@v0.9.1", "-pure", "-step-budget", "-i", "module.wasm", "-o", filepath.Join(dst, "module.go"), "-pkg", "extension", "-import", module+"/gphpbuild/extension"); err != nil {
			return err
		}
	} else {
		info.Target = runtime.GOOS + "/" + runtime.GOARCH
		if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
			return fmt.Errorf("unsupported native extension target %s", info.Target)
		}
		cc := os.Getenv("CC")
		if cc == "" {
			cc = "cc"
		}
		args = append(args, "-fPIC", "-fvisibility=hidden")
		if mode == "load" {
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
	}
	adapter, err := adapters.ReadFile("adapters/" + mode + ".txt")
	if err != nil {
		return err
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
	return os.WriteFile(filepath.Join(dst, "gphp-extension.json"), manifest, 0644)
}

// Only explicitly selected, trusted build inputs become Go imports.
func attachExtensions(temp string, spec app.Spec, mod []byte, env []string) ([]byte, string, error) {
	cgo := "0"
	if len(spec.ExtensionPaths) == 0 {
		return mod, cgo, nil
	}
	var imports, init strings.Builder
	imports.WriteString("package main\nimport (\n\"github.com/syumai/go-php/internal/app\"\n")
	init.WriteString("func init(){\n")
	load := false
	for i, source := range spec.ExtensionPaths {
		name := fmt.Sprintf("ext%d", i)
		dst := filepath.Join(temp, name)
		if filepath.Ext(source) == ".c" {
			if err := os.Mkdir(dst, 0700); err != nil {
				return nil, "", err
			}
			if err := compileExtension(context.Background(), []string{source}, dst, false); err != nil {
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
		if json.Unmarshal(data, &info) != nil || info.ABI != 1 {
			return nil, "", fmt.Errorf("invalid gphp extension %s", source)
		}
		switch info.Mode {
		case "link":
			cgo = "1"
		case "load":
			load = true
		case "wasm":
		default:
			return nil, "", fmt.Errorf("invalid extension backend %s", info.Mode)
		}
		if info.Mode != "wasm" {
			if len(env) > 0 {
				return nil, "", fmt.Errorf("scratch images require extensions built with gphp ext build -wasm")
			}
			osname, arch := os.Getenv("GOOS"), os.Getenv("GOARCH")
			if osname == "" {
				osname = runtime.GOOS
			}
			if arch == "" {
				arch = runtime.GOARCH
			}
			if info.Target != osname+"/"+arch {
				return nil, "", fmt.Errorf("%s requires %s", source, info.Target)
			}
		}
		fmt.Fprintf(&imports, "%s %q\n", name, module+"/gphpbuild/"+name)
		fmt.Fprintf(&init, "app.Extensions=append(app.Extensions,%s.Open)\n", name)
	}
	if load {
		mod = append(mod, []byte("\nrequire github.com/ebitengine/purego v0.11.3\n")...)
	}
	return mod, cgo, os.WriteFile(filepath.Join(temp, "extensions.go"), []byte(imports.String()+")\n"+init.String()+"}\n"), 0600)
}

func runExtensions(ctx context.Context, root string, spec app.Spec, args []string) (int, error) {
	temp, err := os.MkdirTemp("", "gphp-run-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(temp)
	spec.DiskRoot = root
	exe := filepath.Join(temp, "run")
	if err = build(root, exe, spec); err != nil {
		return 1, err
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}
