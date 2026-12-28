package purego

import (
	"archive/zip"
	"bytes"
	"math"
	"strconv"
	"testing"
)

func TestRejectUntrustedArguments(t *testing.T) {
	for _, tc := range []struct {
		op   string
		args []string
	}{
		{"unregistered", []string{""}}, {"random", []string{"", "-1"}},
		{"random", []string{"", strconv.Itoa(limit + 1)}},
		{"add", []string{codec.EncodeToString([]byte("1e9999999")), "2", "3"}},
		{"mul", []string{"MQ==", "1", "2147483647"}},
		{"gmp_pow", []string{"Mg==", "999999999"}},
		{"inflate", []string{"not base64", "1"}},
		{"substr", nil},
	} {
		if _, err := Call(tc.op, tc.args); err == nil {
			t.Errorf("%s: accepted invalid arguments", tc.op)
		}
	}
	for _, length := range []int{math.MinInt, math.MaxInt} {
		if _, err := text("substr", "東京", []string{"1", strconv.Itoa(length)}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDecompressionLimits(t *testing.T) {
	for _, name := range []string{"../outside", "/absolute", "file:stream", "a\\b", "file"} {
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		size := 1
		if name == "file" {
			size = limit + 1
		}
		if _, err = f.Write(make([]byte, size)); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		if got, err := unpack(buf.Bytes()); err != nil || got != false {
			t.Fatalf("unexpected ZIP result for %q", name)
		}
	}
}
