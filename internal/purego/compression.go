package purego

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"io"
)

func compression(op string, b []byte, n int) (any, error) {
	in := bytes.NewReader(b)
	var out bytes.Buffer
	var r io.ReadCloser
	var w io.WriteCloser
	var err error
	switch op {
	case "gzip", "zlib", "deflate":
		if n < -1 || n > 9 {
			return nil, invalid
		}
		switch op {
		case "gzip":
			w, err = gzip.NewWriterLevel(&out, n)
		case "zlib":
			w, err = zlib.NewWriterLevel(&out, n)
		case "deflate":
			w, err = flate.NewWriter(&out, n)
		}
		if err != nil {
			return nil, err
		}
		if _, err = w.Write(b); err != nil {
			return nil, err
		}
		if err = w.Close(); err != nil {
			return nil, err
		}
		if out.Len() > limit {
			return false, nil
		}
		return codec.EncodeToString(out.Bytes()), nil
	case "gunzip":
		r, err = gzip.NewReader(in)
	case "uncompress":
		r, err = zlib.NewReader(in)
	case "inflate":
		r = flate.NewReader(in)
	default:
		return nil, invalid
	}
	if err != nil {
		return false, nil
	}
	defer r.Close()
	if n < 0 {
		return nil, invalid
	}
	if n == 0 || n > limit {
		n = limit
	}
	data, err := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if err != nil || len(data) > n {
		return false, nil
	}
	return codec.EncodeToString(data), nil
}
