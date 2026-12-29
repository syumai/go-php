package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	php "github.com/syumai/go-php"
	"github.com/syumai/go-php/internal"
)

var section = regexp.MustCompile("(?m)^--([A-Z0-9_]+)--\\r?\\n")
var skipped = errors.New("skipped PHPT")

const skipCode = 77

func sections(data string) (map[string]string, error) {
	matches := section.FindAllStringSubmatchIndex(data, -1)
	fields := map[string]string{}
	for i, m := range matches {
		key := data[m[2]:m[3]]
		switch key {
		case "TEST", "ENV", "STDIN", "CLEAN", "INI", "EXTENSIONS", "SKIPIF", "FILE", "EXPECT", "EXPECTF", "EXPECTREGEX":
		default:
			return nil, fmt.Errorf("unsupported PHPT section %s", key)
		}
		if _, ok := fields[key]; ok {
			return nil, fmt.Errorf("duplicate PHPT section %s", key)
		}
		end := len(data)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		fields[key] = data[m[1]:end]
	}
	for _, key := range []string{"TEST", "FILE"} {
		if _, ok := fields[key]; !ok {
			return nil, fmt.Errorf("missing PHPT section %s", key)
		}
	}
	n := 0
	for _, key := range []string{"EXPECT", "EXPECTF", "EXPECTREGEX"} {
		if _, ok := fields[key]; ok {
			n++
		}
	}
	if n != 1 {
		return nil, errors.New("PHPT requires exactly one expectation")
	}
	return fields, nil
}

func runPHPT(ctx context.Context, p *php.PHP, cfg php.Config, name string) (outErr error) {
	eval := func(p *php.PHP, source string) (string, error) {
		r, err := p.Eval(ctx, source)
		if errors.Is(err, php.ErrClosed) {
			return "", err
		}
		if code, ok := php.ExitCode(err); ok && code == 0 {
			err = nil
		}
		if err != nil {
			return "", fmt.Errorf("PHPT execution: %v", err)
		}
		if r.Error != nil {
			return "", fmt.Errorf("PHPT error: %v", r.Error)
		}
		if r.Stderr != "" {
			return "", errors.New(r.Stderr)
		}
		return strings.TrimSpace(strings.ReplaceAll(r.Stdout, "\r\n", "\n")), nil
	}
	path := base64.StdEncoding.EncodeToString([]byte("/" + name))
	data, err := eval(p, "echo base64_encode(file_get_contents(base64_decode('"+path+"')));")
	if err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return err
	}
	fields, err := sections(string(raw))
	if err != nil {
		return err
	}
	_, stdin := fields["STDIN"]
	{
		cfg.FS = &internal.FixtureFS{FS: cfg.FS, Root: cfg.Root, Image: cfg.Image, Name: strings.TrimSuffix(name, ".phpt") + ".php", Source: []byte(fields["FILE"])}
		cfg.Root, cfg.Image = "", nil
		if stdin {
			cfg.Stdin = strings.NewReader(fields["STDIN"])
		}
		env := append([]string(nil), cfg.Env...)
		for _, line := range strings.Split(strings.TrimSpace(fields["ENV"]), "\n") {
			line = strings.TrimSuffix(line, "\r")
			if line == "" {
				continue
			}
			key, _, ok := strings.Cut(line, "=")
			if !ok || key == "" || strings.ContainsRune(line, 0) {
				return errors.New("invalid PHPT ENV setting")
			}
			keep := env[:0]
			for _, entry := range env {
				if !strings.HasPrefix(entry, key+"=") {
					keep = append(keep, entry)
				}
			}
			env = append(keep, line)
		}
		cfg.Env = env
		if err := p.Close(); err != nil {
			return err
		}
		p, err = php.New(cfg)
		if err != nil {
			return err
		}
		defer func() { outErr = errors.Join(outErr, p.Close()) }()
		if stdin {
			if _, err := eval(p, `if (!defined('STDIN')) define('STDIN',fopen('php://stdin','rb'));`); err != nil {
				return err
			}
		}
	}
	for _, ext := range strings.Fields(fields["EXTENSIONS"]) {
		v, err := p.Call(ctx, "extension_loaded", php.ValueOf(ext))
		if err != nil {
			return err
		}
		ok, err := php.As[bool](v)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: missing %s", skipped, ext)
		}
	}
	if ini, ok := fields["INI"]; ok {
		encoded := base64.StdEncoding.EncodeToString([]byte(ini))
		_, err = eval(p, `(static function(){
        $ini=parse_ini_string(base64_decode('`+encoded+`'));
        if ($ini===false) throw new RuntimeException("Invalid PHPT INI");
        foreach ($ini as $key=>$value) {
            if (!is_string($value)||ini_set($key,$value)===false) throw new RuntimeException("Unsupported PHPT directive ".$key);
        }
        })();`)
		if err != nil {
			return err
		}
	}
	// Resolve magic constants only in PHP tokens. Never rewrite quoted
	// strings, comments or inline HTML and never overwrite a sibling file.
	fixture := func(p *php.PHP, src, suffix string) (string, error) {
		if strings.Contains(strings.ToUpper(src), "__DIR__") || strings.Contains(strings.ToUpper(src), "__FILE__") {
			encode := func(s string) string { return "base64_decode('" + base64.StdEncoding.EncodeToString([]byte(s)) + "')" }
			file := "/" + strings.TrimSuffix(name, ".phpt") + suffix
			result, err := eval(p, `(static function($src,$file){
                $out='';
                foreach(token_get_all($src) as $t){
                    $out.=is_string($t)?$t:match($t[0]){
                        T_DIR=>var_export(dirname($file),true),
                        T_FILE=>var_export($file,true),
                        default=>$t[1]
                    };
                }
                echo base64_encode($out);
            })(`+encode(src)+","+encode(file)+");")
			if err != nil {
				return "", err
			}
			b, err := base64.StdEncoding.DecodeString(result)
			if err != nil {
				return "", err
			}
			src = string(b)
		}
		return eval(p, "?>"+src)
	}
	if src := fields["SKIPIF"]; src != "" {
		probeCfg := cfg
		probeCfg.Stdin = strings.NewReader("")
		probe, err := php.New(probeCfg)
		if err != nil {
			return err
		}
		result, err := fixture(probe, src, ".skip.php")
		if closeErr := probe.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
		if strings.HasPrefix(strings.ToLower(result), "skip") {
			return fmt.Errorf("%w: %s", skipped, result)
		}
		if result != "" {
			return fmt.Errorf("unexpected SKIPIF output %q", result)
		}
	}
	if src := fields["CLEAN"]; src != "" {
		defer func() {
			// Preserve private mount changes while the interpreter is live.
			// After exit the mount is gone, but disk writes still need cleanup.
			result, err := fixture(p, src, ".clean.php")
			if errors.Is(err, php.ErrClosed) {
				fresh, e := php.New(cfg)
				err = e
				if e == nil {
					result, err = fixture(fresh, src, ".clean.php")
					if closeErr := fresh.Close(); err == nil {
						err = closeErr
					}
				}
			}
			if err != nil {
				outErr = errors.Join(outErr, fmt.Errorf("PHPT CLEAN: %v", err))
			} else if result != "" {
				outErr = errors.Join(outErr, fmt.Errorf("unexpected CLEAN output %.512q", result))
			}
		}()
	}
	got, err := fixture(p, fields["FILE"], ".php")
	if err != nil {
		return err
	}
	want := strings.TrimSpace(strings.ReplaceAll(fields["EXPECT"], "\r\n", "\n"))
	matched := got == want
	if _, literal := fields["EXPECT"]; !literal {
		pattern := ""
		if format, ok := fields["EXPECTF"]; ok {
			want = strings.TrimSpace(strings.ReplaceAll(format, "\r\n", "\n"))
			pattern, err = formatPattern(want)
			if err != nil {
				return err
			}
		} else {
			want = strings.TrimSpace(strings.ReplaceAll(fields["EXPECTREGEX"], "\r\n", "\n"))
			pattern = want
		}
		matched, err = matchPattern(ctx, p, pattern, got)
		if err != nil {
			return err
		}
	}
	if !matched {
		return fmt.Errorf("PHPT output mismatch: got %.512q, want %.512q", got, want)
	}
	return nil
}

// PHPT format tokens follow php-src/run-tests.php. Keep %r regions in
// PCRE syntax, including lookarounds and backreferences.
var formatTokens = map[byte]string{
	'e': "/", 's': `[^\r\n]+`, 'S': `[^\r\n]*`, 'a': ".+?", 'A': ".*?", 'w': `\s*`,
	'i': `[+-]?\d+`, 'd': `\d+`, 'x': "[0-9a-fA-F]+", 'c': ".", '0': `\x00`,
	'f': `[+-]?(?:\d+|(?=\.\d))(?:\.\d+)?(?:[Ee][+-]?\d+)?`,
}

func formatPattern(s string) (string, error) {
	var b strings.Builder
	for len(s) > 0 {
		before, after, found := strings.Cut(s, "%")
		b.WriteString(regexp.QuoteMeta(before))
		if !found {
			break
		}
		if strings.HasPrefix(after, "r") {
			raw, tail, ok := strings.Cut(after[1:], "%r")
			if !ok {
				return "", errors.New("unclosed PHPT %r")
			}
			b.WriteString("(" + raw + ")")
			s = tail
		} else if len(after) > 0 && formatTokens[after[0]] != "" {
			b.WriteString(formatTokens[after[0]])
			s = after[1:]
		} else {
			b.WriteByte('%')
			s = after
		}
	}
	return b.String(), nil
}

func matchPattern(ctx context.Context, p *php.PHP, pattern, got string) (bool, error) {
	delim := ""
	for _, r := range "~#!@;=\x01\x02\x03" {
		if !strings.ContainsRune(pattern, r) {
			delim = string(r)
			break
		}
	}
	if delim == "" {
		return false, errors.New("no free PHPT regex delimiter")
	}
	encode := func(s string) string { return "base64_decode('" + base64.StdEncoding.EncodeToString([]byte(s)) + "')" }
	src := "echo @preg_match(" + encode(delim+`\A(?:`+pattern+`)\z`+delim+"s") + "," + encode(got) + ");"
	r, err := p.Eval(ctx, src)
	if errors.Is(err, php.ErrClosed) {
		// exit(0) ends the test interpreter even when the output is valid.
		fresh, e := php.New(php.Config{})
		if e != nil {
			return false, e
		}
		defer fresh.Close()
		r, err = fresh.Eval(ctx, src)
	}
	if err != nil {
		return false, fmt.Errorf("PHPT regex: %v", err)
	}
	if r.Error != nil || r.Stdout != "0" && r.Stdout != "1" {
		return false, errors.New("invalid PHPT expression or PCRE execution error")
	}
	return r.Stdout == "1", nil
}
