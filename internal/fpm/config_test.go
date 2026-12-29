package fpm

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPoolFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pool.conf")
	parse := func(text string) (Config, string, error) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		var c Config
		f := flag.NewFlagSet("pool", flag.ContinueOnError)
		addr := f.String("addr", "", "")
		c.Flags(f)
		if err := ReadPool(f, path); err != nil {
			return c, *addr, err
		}
		return c, *addr, c.Validate()
	}
	c, addr, err := parse(`[app]
 listen = /run/app.sock
 pm = dynamic
 pm.start_servers=3
 pm.min_spare_servers=2
 pm.max_spare_servers=4
 pm.max_children=8
 pm.max_requests=100 ; recycle
 request_terminate_timeout=20
 `)
	if err != nil || addr != "unix:/run/app.sock" || c.MaxChildren != 8 || c.MaxRequests != 100 || c.StartServers != 3 || c.TerminateTimeout != 20*time.Second {
		t.Fatal(c, addr, err)
	}
	for _, invalid := range []string{"[one]\n[two]", "user=nobody", "pm=unknown", "pm.max_children=0", "pm=dynamic\npm.min_spare_servers=4", "pm.process_idle_timeout=-1s", "pm.max_requests=-1"} {
		if _, _, err := parse(invalid); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}
