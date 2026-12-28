package mod

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"

	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	php "github.com/syumai/go-php"
)

//go:embed composer.php
var composerBootstrap []byte

//go:embed process.php
var processPHP []byte

const composerVersion = "2.11.4"
const composerURL = "https://getcomposer.org/download/" + composerVersion + "/composer.phar"
const composerDigest = "564e8ef1c09f08d3e3244b652e61379ee5153a8ea014debce0490ac9f81ec8de"

type lockedPackage struct {
	Name, Type string
	Dist       struct{ Type, URL, Shasum string }
}

var githubZip = regexp.MustCompile(`^https://api\.github\.com/repos/([a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+)/zipball/([0-9a-f]{40})$`)
var packageName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*/[a-z0-9][a-z0-9_.-]*$`)

func (p lockedPackage) archive() (string, string, error) {
	m := githubZip.FindStringSubmatch(p.Dist.URL)
	if !packageName.MatchString(p.Name) || p.Dist.Type != "zip" || m == nil || !fs.ValidPath(m[1]) {
		return "", "", fmt.Errorf("%q needs a public GitHub ZIP pinned to a commit for --locked", p.Name)
	}
	// Composer FileDownloader uses SHA-1 of the original URL as a cache key.
	key := fmt.Sprintf("%s/%x.zip", p.Name, sha1.Sum([]byte(p.Dist.URL)))
	return key, "https://codeload.github.com/" + m[1] + "/legacy.zip/" + m[2], nil
}

func checkArchive(data []byte, sum string) error {
	if sum != "" && !strings.EqualFold(fmt.Sprintf("%x", sha1.Sum(data)), sum) {
		return fmt.Errorf("composer.lock checksum mismatch")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	var size uint64
	for _, entry := range z.File {
		if !fs.ValidPath(strings.TrimSuffix(entry.Name, "/")) || strings.ContainsAny(entry.Name, "\\:") || (!entry.Mode().IsRegular() && !entry.FileInfo().IsDir()) {
			return fmt.Errorf("unsupported ZIP entry %q", entry.Name)
		}
		if entry.UncompressedSize64 > (512<<20)-size {
			return fmt.Errorf("package exceeds 512 MiB unpacked")
		}
		size += entry.UncompressedSize64
	}
	return nil
}

func composerCache() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gphp", "composer"), nil
}

func fetchComposerFile(ctx context.Context, cache, key, url string, check func([]byte) error) ([]byte, error) {
	file := filepath.Join(cache, key)
	if data, err := os.ReadFile(file); err == nil && check(data) == nil {
		return data, nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 128<<20+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 128<<20 {
		return nil, fmt.Errorf("%s exceeds 128 MiB", url)
	}
	if err := check(data); err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".download-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return data, os.Rename(tmp.Name(), file)
}

func preparePackages(ctx context.Context, cache, dir string, packages []lockedPackage, extract bool) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	slots := make(chan struct{}, 6)
	for _, pkg := range packages {
		if pkg.Type == "metapackage" {
			continue
		}
		if ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			key, url, err := pkg.archive()
			var data []byte
			if err == nil {
				data, err = fetchComposerFile(ctx, cache, key, url, func(b []byte) error { return checkArchive(b, pkg.Dist.Shasum) })
			}
			if err == nil && extract {
				err = unpack(data, filepath.Join(dir, pkg.Name))
			} else if err == nil {
				file := filepath.Join(dir, "files", key)
				if err = os.MkdirAll(filepath.Dir(file), 0700); err == nil {
					err = os.WriteFile(file, data, 0600)
				}
			}
			if err != nil {
				once.Do(func() { first = fmt.Errorf("%s: %w", pkg.Name, err); cancel() })
			}
		})
	}
	wg.Wait()
	if first != nil {
		return first
	}
	return ctx.Err()
}

func download(ctx context.Context, root string, args []string) (int, error) {
	flags := []string{"install", "--no-plugins", "--no-scripts", "--no-interaction", "--no-progress", "--prefer-dist"}
	for _, arg := range args {
		switch {
		case arg == "--locked", arg == "--composer":
		case arg == "--no-dev", strings.HasPrefix(arg, "--ignore-platform-req="):
			flags = append(flags, arg)
		default:
			return 2, fmt.Errorf("unsupported locked install option %s", arg)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "composer.lock"))
	if err != nil {
		return 1, fmt.Errorf("run gphp mod tidy to generate a lockfile: %w", err)
	}
	var lock struct {
		Packages []lockedPackage
		Dev      []lockedPackage `json:"packages-dev"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return 1, err
	}
	if lock.Packages == nil {
		return 1, fmt.Errorf("invalid composer.lock: missing packages")
	}
	if !slices.Contains(args, "--no-dev") {
		lock.Packages = append(lock.Packages, lock.Dev...)
	}
	cache, err := composerCache()
	if err != nil {
		return 1, err
	}
	if !slices.Contains(args, "--composer") {
		return installLocked(ctx, root, cache, lock.Packages, args)
	}
	phar, err := composerPHAR(ctx, cache)
	if err != nil {
		return 1, err
	}
	dir, err := os.MkdirTemp(".", ".gphp-mod-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(dir)
	dir = filepath.Base(dir)
	for name, content := range map[string][]byte{"composer.phar": phar, "process.php": processPHP, "install.php": composerBootstrap, "config.json": []byte(`{"repositories":{"packagist.org":false}}`)} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			return 1, err
		}
	}
	fmt.Fprintf(os.Stderr, "gphp: preparing %d locked packages\n", len(lock.Packages))
	if err := preparePackages(ctx, cache, dir, lock.Packages, false); err != nil {
		return 1, err
	}
	p, err := php.New(php.Config{
		Root: ".", Stdout: os.Stdout, Stderr: os.Stderr,
		Env: []string{
			"GPHP_CLI=1", "COMPOSER_HOME=/" + dir, "COMPOSER_CACHE_DIR=/" + dir,
			"COMPOSER_DISABLE_NETWORK=1", "COMPOSER_ROOT_VERSION=1.0.0",
		},
	})
	if err != nil {
		return 1, err
	}
	defer p.Close()
	err = p.RunFile(ctx, dir+"/install.php", flags)
	if code, ok := php.ExitCode(err); ok {
		return code, nil
	}
	return 0, err
}
