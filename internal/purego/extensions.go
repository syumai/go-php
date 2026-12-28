// Package purego implements a bounded subset of optional PHP extensions.
// Guest data is untrusted, including calls that bypass the PHP wrappers.
// Operations accept values only, never host paths, handles or URLs.
package purego

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const limit = 4 << 20

var invalid = errors.New("invalid or unsupported Pure Go extension arguments")
var codec = base64.StdEncoding

// Call uses base64 for arbitrary PHP byte strings crossing the JSON bridge.
func Call(op string, args []string) (any, error) {
	if len(args) < 1 || len(args) > 8 {
		return nil, invalid
	}
	var n int
	for _, s := range args {
		n += len(s)
		if n > codec.EncodedLen(limit)+256 {
			return nil, invalid
		}
	}
	b, err := codec.DecodeString(args[0])
	if err != nil || len(b) > limit {
		return nil, invalid
	}
	a := args[1:]
	if name, ok := strings.CutPrefix(op, "gmp_"); ok {
		return integer(name, b, a)
	}
	switch op {
	case "decode", "jpeg", "png":
		return raster(op, b, a)
	case "iconv":
		if len(a) != 2 {
			return nil, invalid
		}
		return convert(b, a[0], a[1])
	case "zip":
		return pack(b)
	case "unzip":
		return unpack(b)
	case "mime":
		return http.DetectContentType(b), nil
	case "valid":
		return utf8.Valid(b), nil
	case "strlen", "substr", "strpos", "lower", "upper", "count":
		if !utf8.Valid(b) {
			return nil, invalid
		}
		return text(op, string(b), a)
	case "ctype":
		if len(a) != 1 {
			return nil, invalid
		}
		return classify(b, a[0])
	case "gzip", "zlib", "deflate", "gunzip", "uncompress", "inflate":
		if len(a) != 1 {
			return nil, invalid
		}
		i, err := strconv.Atoi(a[0])
		if err != nil {
			return nil, invalid
		}
		return compression(op, b, i)
	case "digest", "random", "encrypt", "decrypt":
		return cryptoCall(op, b, a)
	case "add", "sub", "mul", "div", "comp", "mod":
		return decimal(op, string(b), a)
	}
	return nil, invalid
}

func position(pos, size int) int {
	if pos < 0 {
		return max(0, size+pos)
	}
	return min(size, pos)
}

func text(op, s string, a []string) (any, error) {
	switch op {
	case "strlen":
		return utf8.RuneCountInString(s), nil
	case "lower":
		return strings.ToLower(s), nil
	case "upper":
		return strings.ToUpper(s), nil
	case "count":
		if len(a) != 1 || a[0] == "" {
			return nil, invalid
		}
		return strings.Count(s, a[0]), nil
	}
	if len(a) != 2 {
		return nil, invalid
	}
	off, err := strconv.Atoi(a[0])
	if err != nil {
		return nil, invalid
	}
	size := utf8.RuneCountInString(s)
	start := position(off, size)
	if op == "strpos" {
		if off < -size || off > size {
			return nil, invalid
		}
		rest := string([]rune(s)[start:])
		i := strings.Index(rest, a[1])
		if i < 0 {
			return false, nil
		}
		return start + utf8.RuneCountInString(rest[:i]), nil
	}
	end := size
	if a[1] != "" {
		length, err := strconv.Atoi(a[1])
		if err != nil {
			return nil, invalid
		}
		if length < 0 {
			end = max(start, position(length, size))
		} else {
			end = start + min(size-start, length)
		}
	}
	return string([]rune(s)[start:end]), nil
}

func classify(s []byte, kind string) (bool, error) {
	for _, c := range s {
		digit := c >= '0' && c <= '9'
		upper := c >= 'A' && c <= 'Z'
		lower := c >= 'a' && c <= 'z'
		var ok bool
		switch kind {
		case "alpha":
			ok = upper || lower
		case "alnum":
			ok = upper || lower || digit
		case "lower":
			ok = lower
		case "upper":
			ok = upper
		case "digit":
			ok = digit
		case "xdigit":
			ok = digit || (upper && c <= 'F') || (lower && c <= 'f')
		case "cntrl":
			ok = c < 32 || c == 127
		case "space":
			ok = c == ' ' || (c >= 9 && c <= 13)
		case "graph":
			ok = c >= 33 && c <= 126
		case "print":
			ok = c >= 32 && c <= 126
		case "punct":
			ok = c >= 33 && c <= 126 && !upper && !lower && !digit
		default:
			return false, invalid
		}
		if !ok {
			return false, nil
		}
	}
	return len(s) > 0, nil
}
