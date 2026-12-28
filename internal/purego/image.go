package purego

import (
	"bytes"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"strconv"
)

// A guest keeps pixel data in an RGBA byte string. No host resource or
// path is associated with a GdImage, even after a failed request.
func raster(op string, b []byte, a []string) (any, error) {
	const maxPixels = 1 << 19
	valid := func(w, h int) bool { return w > 0 && h > 0 && w <= 8192 && h <= 8192 && w*h <= maxPixels }
	if op == "decode" {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || !valid(cfg.Width, cfg.Height) {
			return false, nil
		}
		src, _, err := image.Decode(bytes.NewReader(b))
		if err != nil || src.Bounds().Size() != image.Pt(cfg.Width, cfg.Height) {
			return false, nil
		}
		dst := image.NewNRGBA(src.Bounds())
		draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
		return []any{cfg.Width, cfg.Height, codec.EncodeToString(dst.Pix)}, nil
	}
	if len(a) != 3 {
		return nil, invalid
	}
	w, e1 := strconv.Atoi(a[0])
	h, e2 := strconv.Atoi(a[1])
	quality, e3 := strconv.Atoi(a[2])
	if e1 != nil || e2 != nil || e3 != nil || !valid(w, h) || len(b) != 4*w*h {
		return nil, invalid
	}
	src := &image.NRGBA{Pix: b, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
	var out bytes.Buffer
	var err error
	switch op {
	case "png":
		if quality < -1 || quality > 9 {
			return false, nil
		}
		enc := png.Encoder{}
		switch quality {
		case 0:
			enc.CompressionLevel = png.NoCompression
		case 1, 2, 3:
			enc.CompressionLevel = png.BestSpeed
		case 7, 8, 9:
			enc.CompressionLevel = png.BestCompression
		}
		err = enc.Encode(&out, src)
	case "jpeg":
		if quality == -1 {
			quality = 75
		}
		if quality < 0 || quality > 100 {
			return false, nil
		}
		err = jpeg.Encode(&out, src, &jpeg.Options{Quality: max(quality, 1)})
	default:
		return nil, invalid
	}
	if err != nil || out.Len() > limit {
		return false, nil
	}
	return codec.EncodeToString(out.Bytes()), nil
}
