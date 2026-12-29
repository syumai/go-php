package gphp

import (
	"archive/zip"
	"bytes"
	"debug/buildinfo"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"

	php "github.com/syumai/go-php"
)

// Retain notice verification for previously distributed core binaries.
const coreVersion = "v0.2.1-core.1"
const coreSum = "h1:drhjd2rr2U+qCdSIjcnB+itGCjxHTCsiXAFRtqm1Xv4="

type runtimeProfile struct{ version, sum, label string }

var coreProfile = runtimeProfile{coreVersion, coreSum, "Pure Go extensions"}
var profiles = map[string]runtimeProfile{
	coreVersion:     coreProfile,
	"v0.2.1-pecl.1": {"v0.2.1-pecl.1", "h1:/XyOW8FTZIB1Lcp3UuzK+XKxmPjQT2M5u2RtcVFehEg=", "PECL extensions"},
	"v0.2.1-sdk.1":  {"v0.2.1-sdk.1", "h1:a8/gZRCk5HYq5iU4FhNXHBi4LAo/WXcjj+0h5Exi/B8=", "Zend extension SDK"},
	sdkVersion:      {sdkVersion, sdkSum, "Native extension SDK"},
}

const archiveMarker = "gphp-app-v1"

func licenses(args []string, w io.Writer) error {
	f := flag.NewFlagSet("licenses", flag.ContinueOnError)
	cache := f.String("modcache", "", "Go module cache for additional dependencies (defaults to go env GOMODCACHE)")
	target := f.String("binary", "", "inspect a Go executable or gphp application without running it")
	strict := f.Bool("strict", false, "fail on unresolved components")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("expected gphp licenses [-strict] [-binary executable]")
	}
	if *target == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		*target = exe
	}
	info, err := buildinfo.ReadFile(*target)
	if err != nil {
		return err
	}
	var r noticeReport
	fmt.Fprintln(&r, "Original php-wasm and go-php code is MIT licensed. See DISTRIBUTION.md for third-party terms.")
	fmt.Fprintf(&r, "Go executable %s (%s)\n", info.Path, info.GoVersion)
	for _, setting := range info.Settings {
		if setting.Key == "-tags" && setting.Value == "gphp_ext" {
			r.review("include notices for the selected C extensions, their linked libraries and generated code")
		}
	}
	var runtimeFound, translationFound bool
	own, _ := debug.ReadBuildInfo()
	files := php.DistributionFiles()
	for _, m := range append([]*debug.Module{&info.Main}, info.Deps...) {
		if m.Path == module+"/gphpbuild" {
			continue
		}
		fmt.Fprintf(&r, "Module %s %s\n", m.Path, m.Version)
		if m.Path == runtimeModule {
			translationFound = true
			var profile runtimeProfile
			if m.Replace != nil && m.Replace.Path == runtimeModule {
				profile = profiles[m.Replace.Version]
			}
			if profile.version != "" {
				if m.Replace.Sum != profile.sum {
					return fmt.Errorf("unexpected runtime module checksum")
				}
				fmt.Fprintf(&r, "Replaced by %s %s (%s)\n", runtimeModule, profile.version, profile.label)
				if *cache == "" {
					out, err := exec.Command("go", "env", "GOMODCACHE").Output()
					if err != nil {
						return fmt.Errorf("locate runtime notices with -modcache: %w", err)
					}
					*cache = strings.TrimSpace(string(out))
				}
				// Use the exact selected distribution's notices.
				fsys := os.DirFS(filepath.Join(*cache, runtimeModule+"@"+profile.version))
				files = fsys
			} else if !sameRuntime(own, m) {
				r.review("confirm the phpwasm2go version and notices match this gphp build")
			}
			continue
		}
		if m.Path != module {
			if m.Replace != nil {
				m = m.Replace
				fmt.Fprintf(&r, "Replaced by %s %s\n", m.Path, m.Version)
			}
			if *cache == "" {
				out, _ := exec.Command("go", "env", "GOMODCACHE").Output()
				*cache = strings.TrimSpace(string(out))
			}
			if err := r.goModule(*cache, m); err != nil {
				return err
			}
			continue
		}
		runtimeFound = true
		if m.Replace != nil || own == nil || m.Version == "" || m.Version == "(devel)" || m.Version != own.Main.Version {
			r.review("confirm the runtime matches this gphp build, including any local replacements")
		}
	}
	if !runtimeFound {
		return fmt.Errorf("no go-php module found in build information")
	}
	if !translationFound {
		r.review("no separate phpwasm2go module found, check notices with the original builder")
	}
	for _, name := range []string{"LICENSE", "THIRD_PARTY_NOTICES", "php-wasi.sha256"} {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		fmt.Fprintf(&r, "\n===== %s =====\n%s\n", name, data)
	}
	if info.Path == module+"/gphpbuild" {
		data, err := os.ReadFile(*target)
		if err != nil {
			return err
		}
		z, err := embeddedArchive(data)
		if err != nil {
			return err
		}
		if err = r.application(z); err != nil {
			return err
		}
	}
	fmt.Fprintln(&r, "\nManual review required for asset rights, custom code, source delivery and relinking. This report does not establish compliance.")
	sort.Strings(r.issues)
	for _, s := range r.issues {
		fmt.Fprintln(&r, "REVIEW", s)
	}
	if _, err = r.WriteTo(w); err != nil {
		return err
	}
	if *strict && len(r.issues) != 0 {
		return fmt.Errorf("%d unresolved items", len(r.issues))
	}
	return nil
}

// Locate the packed ZIP by its end record, without executing the app or
// unpacking paths on disk. The Go linker may place other data after the ZIP.
func embeddedArchive(data []byte) (*zip.Reader, error) {
	for end := len(data); end > 0; {
		i := bytes.LastIndex(data[:end], []byte(archiveMarker))
		if i < 22 {
			break
		}
		end = i
		if string(data[i-22:i-18]) != "PK\x05\x06" || int(binary.LittleEndian.Uint16(data[i-2:i])) != len(archiveMarker) {
			continue
		}
		buf := data[:i+len(archiveMarker)]
		if z, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf))); err == nil && z.Comment == archiveMarker {
			return z, nil
		}
	}
	return nil, fmt.Errorf("no marked application archive, rebuild with this version of gphp")
}

type noticeReport struct {
	bytes.Buffer
	issues []string
	total  int
}

func (r *noticeReport) review(s string) { r.issues = append(r.issues, s) }

func (r *noticeReport) read(f *zip.File) ([]byte, error) {
	src, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	const max = 16 << 20
	b, err := io.ReadAll(io.LimitReader(src, int64(max-r.total+1)))
	r.total += len(b)
	if r.total > max {
		return nil, fmt.Errorf("application notice and metadata limit exceeded")
	}
	return b, err
}

func licenseText(name string) bool {
	base := strings.ToUpper(path.Base(name))
	return strings.HasPrefix(base, "LICEN") || strings.HasPrefix(base, "COPYING") || strings.HasPrefix(base, "OFL")
}

func isNotice(name string) bool {
	base := strings.ToUpper(path.Base(name))
	switch path.Ext(base) {
	case ".PHP", ".GO", ".JS", ".TS", ".JSON", ".PY", ".SH":
		return false
	}
	for _, prefix := range []string{"LICENSE", "LICENCE", "COPYING", "COPYRIGHT", "NOTICE", "OFL", "THIRD_PARTY_NOTICES"} {
		if base == prefix || strings.HasPrefix(base, prefix+".") || strings.HasPrefix(base, prefix+"-") {
			return true
		}
	}
	return false
}

type composerPackage struct {
	Name        string
	Version     string
	License     []string
	InstallPath string `json:"install-path"`
}

func (r *noticeReport) application(z *zip.Reader) error {
	notices := map[string]bool{}
	dirs := map[string]bool{}
	var metadata []*zip.File
	hasVendor := false
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !fs.ValidPath(f.Name) {
			return fmt.Errorf("invalid archive path %q", f.Name)
		}
		if strings.Contains("/"+f.Name, "/vendor/") {
			hasVendor = true
		}
		if strings.HasSuffix("/"+f.Name, "/composer/installed.json") {
			metadata = append(metadata, f)
		}
		for d := path.Dir(f.Name); d != "." && !dirs[d]; d = path.Dir(d) {
			dirs[d] = true
		}
		if !isNotice(f.Name) {
			continue
		}
		data, err := r.read(f)
		if err != nil {
			return err
		}
		fmt.Fprintf(r, "\n===== Application %q =====\n%s\n", f.Name, data)
		if licenseText(f.Name) && len(bytes.TrimSpace(data)) != 0 {
			notices[path.Dir(f.Name)] = true
		}
	}
	if !notices["."] {
		r.review("no application license file at the archive root")
	}
	if hasVendor && len(metadata) == 0 {
		r.review("vendor files without Composer installed.json")
	}
	for _, f := range metadata {
		data, err := r.read(f)
		if err != nil {
			return err
		}
		var installed struct{ Packages []composerPackage }
		if err = json.Unmarshal(data, &installed); err != nil || installed.Packages == nil {
			if err = json.Unmarshal(data, &installed.Packages); err != nil {
				return fmt.Errorf("%s: %w", f.Name, err)
			}
		}
		if installed.Packages == nil {
			return fmt.Errorf("missing package list in %s", f.Name)
		}
		for _, pkg := range installed.Packages {
			if pkg.Name == "" {
				return fmt.Errorf("unnamed package in %s", f.Name)
			}
			rel := pkg.InstallPath
			if rel == "" {
				rel = "../" + pkg.Name
			}
			dir := path.Join(path.Dir(f.Name), rel)
			if !dirs[dir] {
				continue
			}
			fmt.Fprintf(r, "Composer %q %q %q\n", pkg.Name, pkg.Version, strings.Join(pkg.License, ", "))
			if !notices[dir] {
				r.review("missing license text for " + pkg.Name)
			}
			if len(pkg.License) == 0 {
				r.review("missing Composer license declaration for " + pkg.Name)
			}
		}
	}
	return nil
}

// Module cache paths escape capital letters. Only inspect downloaded modules,
// never follow a local replacement path supplied by an executable.
var moduleName = regexp.MustCompile(`^[a-zA-Z0-9._~+-]+(/[a-zA-Z0-9._~+-]+)*$`)
var moduleVersion = regexp.MustCompile(`^v[0-9][a-zA-Z0-9.+-]*$`)

func escapeModule(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('!')
			c += 'a' - 'A'
		}
		b.WriteRune(c)
	}
	return b.String()
}

func (r *noticeReport) goModule(cache string, m *debug.Module) error {
	missing := "supply terms for Go module " + m.Path + " " + m.Version
	if cache == "" || !fs.ValidPath(m.Path) || !moduleName.MatchString(m.Path) || !moduleVersion.MatchString(m.Version) {
		r.review(missing)
		return nil
	}
	root, err := os.OpenRoot(cache)
	if err != nil {
		r.review(missing)
		return nil
	}
	defer root.Close()
	dir := escapeModule(m.Path + "@" + m.Version)
	items, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		r.review(missing)
		return nil
	}
	found := false
	for _, item := range items {
		if !isNotice(item.Name()) || !item.Type().IsRegular() {
			continue
		}
		name := path.Join(dir, item.Name())
		fi, err := item.Info()
		if err != nil {
			return err
		}
		if fi.Size() > 4<<20 {
			return fmt.Errorf("%q is too large", name)
		}
		data, err := fs.ReadFile(root.FS(), name)
		if err != nil {
			return err
		}
		fmt.Fprintf(r, "\n===== Go module %q =====\n%s\n", name, data)
		if licenseText(item.Name()) && len(bytes.TrimSpace(data)) > 0 {
			found = true
		}
	}
	if !found {
		r.review(missing)
	}
	return nil
}

// Only reuse bundled notices for the exact same published runtime.
func sameRuntime(own *debug.BuildInfo, target *debug.Module) bool {
	if own == nil || target.Replace != nil || target.Version == "" || target.Version == "(devel)" {
		return false
	}
	for _, m := range own.Deps {
		if m.Path == runtimeModule {
			return m.Replace == nil && target.Version == m.Version && target.Sum == m.Sum
		}
	}
	return false
}
