package fpm

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// ReadPool applies one pool section in argument order. Reject unsupported
// directives rather than silently ignoring privilege or isolation settings.
func ReadPool(f *flag.FlagSet, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	keys := map[string]string{
		"listen": "addr", "pm": "pm", "pm.max_children": "max-children", "pm.max_requests": "max-requests",
		"pm.start_servers": "start-servers", "pm.min_spare_servers": "min-spare-servers",
		"pm.max_spare_servers": "max-spare-servers", "pm.process_idle_timeout": "process-idle-timeout",
		"request_terminate_timeout": "request-terminate-timeout",
	}
	section := ""
	scan := bufio.NewScanner(file)
	for line := 1; scan.Scan(); line++ {
		raw, _, _ := strings.Cut(scan.Text(), ";")
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
			if section != "" || raw == "[global]" || raw == "[]" {
				return fmt.Errorf("%s:%d: expected a single pool", path, line)
			}
			section = raw
			continue
		}
		key, value, ok := strings.Cut(raw, "=")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		name := keys[key]
		if !ok || name == "" || value == "" {
			return fmt.Errorf("%s:%d: unsupported pool setting %q", path, line, key)
		}
		switch name {
		case "addr":
			if strings.HasPrefix(value, "/") {
				value = "unix:" + value
			} else if _, err := strconv.ParseUint(value, 10, 16); err == nil {
				value = net.JoinHostPort("127.0.0.1", value)
			}
		case "process-idle-timeout", "request-terminate-timeout":
			if _, err := strconv.Atoi(value); err == nil {
				value += "s"
			}
		}
		if err := f.Set(name, value); err != nil {
			return fmt.Errorf("%s:%d: %w", path, line, err)
		}
	}
	return scan.Err()
}
