package purego

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

func convert(b []byte, from, to string) (any, error) {
	var runes []rune
	switch strings.ToUpper(from) {
	case "UTF8", "UTF-8":
		if !utf8.Valid(b) {
			return false, nil
		}
		runes = []rune(string(b))
	case "UTF-16LE", "UTF-16BE":
		if len(b)%2 != 0 {
			return false, nil
		}
		var order binary.ByteOrder = binary.LittleEndian
		if strings.EqualFold(from, "UTF-16BE") {
			order = binary.BigEndian
		}
		for len(b) > 0 {
			r := rune(order.Uint16(b))
			b = b[2:]
			if utf16.IsSurrogate(r) {
				if len(b) < 2 {
					return false, nil
				}
				r = utf16.DecodeRune(r, rune(order.Uint16(b)))
				b = b[2:]
				if r == utf8.RuneError {
					return false, nil
				}
			}
			runes = append(runes, r)
		}
	case "ISO-8859-1", "LATIN1", "ASCII":
		for _, v := range b {
			if v >= 128 && strings.EqualFold(from, "ASCII") {
				return false, nil
			}
			runes = append(runes, rune(v))
		}
	default:
		return false, nil
	}
	var out []byte
	switch strings.ToUpper(to) {
	case "UTF-8", "UTF8":
		out = []byte(string(runes))
	case "UTF-16LE", "UTF-16BE":
		var order binary.AppendByteOrder = binary.LittleEndian
		if strings.EqualFold(to, "UTF-16BE") {
			order = binary.BigEndian
		}
		for _, v := range utf16.Encode(runes) {
			out = order.AppendUint16(out, v)
		}
	case "ISO-8859-1", "LATIN1", "ASCII":
		for _, r := range runes {
			if r > 255 || r >= 128 && strings.EqualFold(to, "ASCII") {
				return false, nil
			}
			out = append(out, byte(r))
		}
	default:
		return false, nil
	}
	if len(out) > limit {
		return false, nil
	}
	return codec.EncodeToString(out), nil
}
