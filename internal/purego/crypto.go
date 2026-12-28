package purego

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"strconv"
	"strings"
)

// Only authenticated AES-GCM with a full tag and a 96-bit nonce is exposed.
// Never truncate or zero-pad a key or nonce supplied by the guest.
func cryptoCall(op string, b []byte, a []string) (any, error) {
	if len(a) == 0 {
		return nil, invalid
	}
	switch op {
	case "random":
		n, err := strconv.Atoi(a[0])
		if err != nil || n < 1 || n > limit {
			return nil, invalid
		}
		buf := make([]byte, n)
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		return codec.EncodeToString(buf), nil
	case "digest":
		switch strings.ToLower(a[0]) {
		case "sha256":
			h := sha256.Sum256(b)
			return codec.EncodeToString(h[:]), nil
		case "sha384":
			h := sha512.Sum384(b)
			return codec.EncodeToString(h[:]), nil
		case "sha512":
			h := sha512.Sum512(b)
			return codec.EncodeToString(h[:]), nil
		}
		return false, nil
	}
	if len(a) != 5 {
		return nil, invalid
	}
	size := map[string]int{"aes-128-gcm": 16, "aes-192-gcm": 24, "aes-256-gcm": 32}[strings.ToLower(a[0])]
	key, e1 := codec.DecodeString(a[1])
	iv, e2 := codec.DecodeString(a[2])
	aad, e3 := codec.DecodeString(a[3])
	tag, e4 := codec.DecodeString(a[4])
	if size == 0 || len(key) != size || e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return false, nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return false, nil
	}
	g, err := cipher.NewGCM(block)
	if err != nil || len(iv) != g.NonceSize() {
		return false, nil
	}
	if op == "encrypt" {
		sealed := g.Seal(nil, iv, b, aad)
		return []string{codec.EncodeToString(sealed[:len(b)]), codec.EncodeToString(sealed[len(b):])}, nil
	}
	if len(tag) != g.Overhead() {
		return false, nil
	}
	plain, err := g.Open(nil, iv, append(b, tag...), aad)
	if err != nil {
		return false, nil
	}
	return codec.EncodeToString(plain), nil
}
