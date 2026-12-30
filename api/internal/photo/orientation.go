package photo

import (
	"encoding/binary"
	"image"
	"image/draw"
)

// readJPEGOrientation returns the EXIF orientation tag (1-8) from raw JPEG bytes, or 1 (meaning
// "no rotation needed", the EXIF default) if there is no EXIF data, it's malformed, or the tag
// is missing. It only looks at the file's marker segments; it never decodes pixel data.
func readJPEGOrientation(data []byte) int {
	const noRotation = 1
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return noRotation
	}

	pos := 2
	for pos+4 <= len(data) {
		if data[pos] != 0xFF {
			break
		}
		marker := data[pos+1]

		// SOI/EOI and RSTn carry no length field.
		if marker == 0xD8 || marker == 0xD9 || (marker >= 0xD0 && marker <= 0xD7) {
			pos += 2
			continue
		}
		if marker == 0xDA { // SOS: compressed scan data follows, no more markers to read
			break
		}

		segLen := int(data[pos+2])<<8 | int(data[pos+3])
		if segLen < 2 || pos+2+segLen > len(data) {
			return noRotation
		}
		if marker == 0xE1 { // APP1, where EXIF lives
			if o, ok := orientationFromExif(data[pos+4 : pos+2+segLen]); ok {
				return o
			}
		}
		pos += 2 + segLen
	}
	return noRotation
}

// orientationFromExif reads the Orientation tag (0x0112) out of an APP1 segment's payload
// (starting at "Exif\0\0"), per the TIFF/EXIF tag directory format.
func orientationFromExif(seg []byte) (int, bool) {
	if len(seg) < 8+8 || string(seg[0:6]) != "Exif\x00\x00" {
		return 0, false
	}
	tiff := seg[6:]

	var bo binary.ByteOrder
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I':
		bo = binary.LittleEndian
	case tiff[0] == 'M' && tiff[1] == 'M':
		bo = binary.BigEndian
	default:
		return 0, false
	}

	ifdOffset := int(bo.Uint32(tiff[4:8]))
	if ifdOffset+2 > len(tiff) {
		return 0, false
	}
	count := int(bo.Uint16(tiff[ifdOffset : ifdOffset+2]))
	base := ifdOffset + 2

	for i := 0; i < count; i++ {
		entry := base + i*12
		if entry+12 > len(tiff) {
			break
		}
		tag := bo.Uint16(tiff[entry : entry+2])
		if tag != 0x0112 { // Orientation
			continue
		}
		typ := bo.Uint16(tiff[entry+2 : entry+4])
		if typ != 3 { // SHORT
			return 0, false
		}
		value := int(bo.Uint16(tiff[entry+8 : entry+10]))
		if value < 1 || value > 8 {
			return 0, false
		}
		return value, true
	}
	return 0, false
}

// applyOrientation returns img transformed so that it displays upright, per the EXIF orientation
// tag convention (1-8). An unrecognized value is treated the same as 1 (no transform).
func applyOrientation(img image.Image, orientation int) image.Image {
	n := normalize(img)
	switch orientation {
	case 2:
		return flipH(n)
	case 3:
		return rotate180(n)
	case 4:
		return flipV(n)
	case 5:
		return transpose(n)
	case 6:
		return rotate90CW(n)
	case 7:
		return transverse(n)
	case 8:
		return rotate270CW(n)
	default:
		return n
	}
}

// normalize copies src into an image.NRGBA whose bounds start at (0, 0), so the transform
// functions below can index pixels directly by their position without an offset correction.
func normalize(src image.Image) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func flipH(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, y, src.At(x, y))
		}
	}
	return dst
}

func flipV(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, h-1-y, src.At(x, y))
		}
	}
	return dst
}

func rotate180(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, h-1-y, src.At(x, y))
		}
	}
	return dst
}

// rotate90CW rotates the image 90 degrees clockwise: its top edge becomes the result's right edge.
func rotate90CW(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(h-1-y, x, src.At(x, y))
		}
	}
	return dst
}

// rotate270CW rotates the image 90 degrees counter-clockwise (270 clockwise): its top edge
// becomes the result's left edge.
func rotate270CW(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(y, w-1-x, src.At(x, y))
		}
	}
	return dst
}

// transpose mirrors the image across its top-left-to-bottom-right diagonal: its top edge
// becomes the result's left edge, and its left edge becomes the result's top edge.
func transpose(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(y, x, src.At(x, y))
		}
	}
	return dst
}

// transverse mirrors the image across its top-right-to-bottom-left diagonal: its top edge
// becomes the result's right edge, and its left edge becomes the result's bottom edge.
func transverse(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(h-1-y, w-1-x, src.At(x, y))
		}
	}
	return dst
}
