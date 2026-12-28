package php

import (
	"bytes"
	"io/fs"
	"os"
	"testing"
)

func TestRuntimeDistribution(t *testing.T) {
	files := DistributionFiles()
	want, err := os.ReadFile("php-wasi.sha256")
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(files, "php-wasi.sha256")
	if err != nil || !bytes.Equal(want, got) {
		t.Fatalf("runtime digest mismatch: %s (%v)", got, err)
	}
	data, err := fs.ReadFile(files, "THIRD_PARTY_NOTICES")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"LICENSE", "LICENSE.php", "LICENSE.golang", "LICENSE.gmp", "LICENSE.libiconv", "LICENSE.libmagic", "LICENSE.libzip", "LICENSE.gpl3", "LICENSE.libmbfl", "LICENSE.libbcmath", "NOTICE.runtime.txt", "NOTICE.php.txt"} {
		if bytes.Count(data, []byte("===== "+name+" =====\n")) != 1 {
			t.Errorf("missing or repeated %s", name)
		}
	}
}
