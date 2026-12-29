package gphp

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/syumai/go-php/internal/app"
)

const module = "github.com/syumai/go-php"
const runtimeModule = "github.com/syumai/phpwasm2go"

const sdkVersion = "v0.2.1-sdk.2"
const sdkSum = "h1:rwSUFNjPBABu5eWkhkGoKTEap9sWOaAX1Ax/Y498ThI="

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

func build(ctx context.Context, root, out string, spec app.Spec, env ...string) error {
	return buildProject(ctx, root, out, spec, false, env...)
}
func buildProject(ctx context.Context, root, out string, spec app.Spec, list bool, env ...string) error {
	mod, err := moduleFile()
	if err != nil {
		return err
	}
	useSDK := spec.HasExtensions() && os.Getenv("GPHP_RUNTIME_DIR") == ""
	// Dependency replace directives do not propagate into a generated main module.
	if useSDK {
		mod = fmt.Appendf(mod, "\nreplace %s => %s %s\n", runtimeModule, runtimeModule, sdkVersion)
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
	mod, cgo, err := attachExtensions(ctx, temp, spec, mod, env)
	if err != nil {
		return err
	}
	if spec.DiskRoot != "" {
		if err := os.WriteFile(filepath.Join(temp, "app.zip"), nil, 0600); err != nil {
			return err
		}
	} else if err := pack(ctx, root, filepath.ToSlash(rel), filepath.Join(temp, "app.zip"), spec, list); err != nil {
		return err
	}
	if list {
		return nil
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
func main(){ app.Main(data,%q,extensions) }
`, config)
	if spec.DiskRoot != "" {
		if err := os.WriteFile(filepath.Join(filepath.Dir(dest), "config.json"), config, 0600); err != nil {
			return err
		}
		main = `package main
import("os";"path/filepath";"github.com/syumai/go-php/internal/app")
func main(){
 exe,err:=os.Executable();if err!=nil{panic(err)}
 config,err:=os.ReadFile(filepath.Join(filepath.Dir(exe),"config.json"));if err!=nil{panic(err)}
 app.Main("",string(config),extensions)
}`
	}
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
	if useSDK {
		sum := runtimeModule + " " + sdkVersion + " " + sdkSum + "\n"
		if err := os.WriteFile(filepath.Join(temp, "go.sum"), []byte(sum), 0600); err != nil {
			return err
		}
	}
	output := dest
	if spec.DiskRoot != "" {
		if path, err := cachePath("runners", temp); err == nil && os.MkdirAll(filepath.Dir(path), 0700) == nil {
			output = path
		}
	}
	cmd := exec.CommandContext(ctx, "go", append(args, "-o", output, ".")...)
	cmd.Dir = temp
	cmd.Env = append(append(os.Environ(), "GOWORK=off", "CGO_ENABLED="+cgo), env...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	if output != dest {
		return installRunner(output, dest)
	}
	return nil
}
