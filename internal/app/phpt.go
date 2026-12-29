package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	php "github.com/syumai/go-php"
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
		case "TEST", "EXTENSIONS", "SKIPIF", "FILE", "EXPECT":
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
	for _, key := range []string{"TEST", "FILE", "EXPECT"} {
		if _, ok := fields[key]; !ok {
			return nil, fmt.Errorf("missing PHPT section %s", key)
		}
	}
	return fields, nil
}

func runPHPT(ctx context.Context, p *php.PHP, name string) error {
	eval := func(source string) (string, error) {
		r, err := p.Eval(ctx, source)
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
	data, err := eval("echo file_get_contents(base64_decode('" + path + "'));")
	if err != nil {
		return err
	}
	fields, err := sections(data + "\n")
	if err != nil {
		return err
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
	if src := fields["SKIPIF"]; src != "" {
		result, err := eval("?>" + src)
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
	got, err := eval("?>" + fields["FILE"])
	if err != nil {
		return err
	}
	want := strings.TrimSpace(fields["EXPECT"])
	if got != want {
		return fmt.Errorf("PHPT output mismatch: got %.512q, want %.512q", got, want)
	}
	return nil
}
