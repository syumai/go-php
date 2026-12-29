package gphp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func compiler() string {
	if cc := os.Getenv("CC"); cc != "" {
		return cc
	}
	return "cc"
}

func nativeTarget() string {
	target, arch := os.Getenv("GOOS"), os.Getenv("GOARCH")
	if target == "" {
		target = runtime.GOOS
	}
	if arch == "" {
		arch = runtime.GOARCH
	}
	return target + "/" + arch
}

// Match the compiler that builds the adapter, including its selected sysroot.
func nativeABI(ctx context.Context) (string, error) {
	host := runtime.GOOS + "/" + runtime.GOARCH
	if target := nativeTarget(); target != host {
		return "", fmt.Errorf("native extensions require a %s build host, got %s", target, host)
	}
	args := []string{"-dM", "-E", "-x", "c"}
	if runtime.GOOS == "linux" {
		args = append(args, "-include", "features.h")
	}
	data, err := exec.CommandContext(ctx, compiler(), append(args, "-")...).Output()
	if err != nil {
		return "", fmt.Errorf("probe %s: %w", compiler(), err)
	}
	macros := string(data)
	arch := map[string]string{"arm64": "__aarch64__", "amd64": "__x86_64__"}[runtime.GOARCH]
	if arch != "" && !strings.Contains(macros, "#define "+arch+" ") {
		return "", fmt.Errorf("C compiler does not target %s", host)
	}
	switch runtime.GOOS {
	case "darwin":
		if !strings.Contains(macros, "#define __APPLE__ ") {
			return "", fmt.Errorf("C compiler does not target Darwin")
		}
		return "libSystem", nil
	case "linux":
		if !strings.Contains(macros, "#define __linux__ ") {
			return "", fmt.Errorf("C compiler does not target Linux")
		}
		if strings.Contains(macros, "#define __GLIBC__ ") {
			return "glibc", nil
		}
		return "linux-other", nil
	}
	return "", fmt.Errorf("unsupported native target %s", host)
}

func toolchain(ctx context.Context) error {
	version, err := exec.CommandContext(ctx, "go", "version").Output()
	if err != nil {
		return err
	}
	fmt.Printf("%starget %s\n", version, nativeTarget())
	cc, err := exec.LookPath(compiler())
	if err != nil {
		return err
	}
	info, err := exec.CommandContext(ctx, cc, "--version").Output()
	if err != nil {
		return err
	}
	line, _, _ := strings.Cut(string(info), "\n")
	fmt.Printf("CC %s (%s)\n", cc, line)
	abi, err := nativeABI(ctx)
	if err != nil {
		return err
	}
	fmt.Println("native ABI", abi)
	return nil
}
