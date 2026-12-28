package mod

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	php "github.com/syumai/go-php"
)

//go:embed resolve.php
var resolverPHP []byte

// Only dependency resolution can access the public Packagist metadata API.
// Ordinary PHP applications never receive this binding.
var metadataURL = regexp.MustCompile(`^https://repo\.packagist\.org/(packages|p2/[a-z0-9][a-z0-9_.-]*/[a-z0-9][a-z0-9_.-]*(~dev)?)\.json$`)

func metadata(ctx context.Context, args []php.Value) (php.Value, error) {
	if len(args) != 1 {
		return php.Value{}, fmt.Errorf("expected one Packagist URL")
	}
	url, err := php.As[string](args[0])
	if err != nil || !metadataURL.MatchString(url) {
		return php.Value{}, fmt.Errorf("only public Packagist metadata is supported: %s", url)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return php.Value{}, err
	}
	client := http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return php.Value{}, err
	}
	defer resp.Body.Close()
	const limit = 16 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return php.Value{}, err
	}
	if len(b) > limit {
		return php.Value{}, fmt.Errorf("Packagist metadata too large")
	}
	return php.ValueOf([]any{resp.Status, string(b)}), nil
}

func resolve(ctx context.Context, action string, args []string) (int, error) {
	if action == "require" && len(args) == 0 {
		return 2, fmt.Errorf("expected package[:version]")
	}
	for _, arg := range args {
		if !packageName.MatchString(strings.SplitN(arg, ":", 2)[0]) {
			return 2, fmt.Errorf("expected package[:version], got %q", arg)
		}
	}
	if _, err := checkVendor("vendor"); err != nil {
		return 1, err
	}
	cache, err := composerCache()
	if err != nil {
		return 1, err
	}
	phar, err := composerPHAR(ctx, cache)
	if err != nil {
		return 1, err
	}
	dir, err := os.MkdirTemp(".", ".gphp-resolve-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(dir)
	dir = filepath.Base(dir)
	for name, content := range map[string][]byte{"composer.phar": phar, "process.php": processPHP, "resolve.php": resolverPHP} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			return 1, err
		}
	}
	p, err := php.New(php.Config{
		Root: ".", Stdout: os.Stdout, Stderr: os.Stderr,
		Env: []string{"GPHP_CLI=1", "COMPOSER_HOME=/" + dir, "COMPOSER_ROOT_VERSION=1.0.0"},
	})
	if err != nil {
		return 1, err
	}
	defer p.Close()
	if err := p.Bind("gphp_packagist", metadata); err != nil {
		return 1, err
	}
	flags := []string{action, "--no-install", "--no-interaction", "--no-plugins", "--no-scripts", "--no-progress", "--no-audit"}
	err = p.RunFile(ctx, dir+"/resolve.php", append(flags, args...))
	if code, ok := php.ExitCode(err); ok && code != 0 {
		return code, nil
	} else if !ok && err != nil {
		return 1, err
	}
	return download(ctx, ".", []string{"--locked"})
}

func composerPHAR(ctx context.Context, cache string) ([]byte, error) {
	return fetchComposerFile(ctx, cache, "composer-"+composerDigest+".phar", composerURL, func(b []byte) error {
		if fmt.Sprintf("%x", sha256.Sum256(b)) != composerDigest {
			return fmt.Errorf("Composer PHAR checksum mismatch")
		}
		return nil
	})
}
