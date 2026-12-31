package photo

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"testing"
)

// pngHeader is a PNG that only declares its size. It is a few dozen bytes however large the
// declared image is.
func pngHeader(width, height uint32) []byte {
	ihdr := []byte("IHDR")
	ihdr = binary.BigEndian.AppendUint32(ihdr, width)
	ihdr = binary.BigEndian.AppendUint32(ihdr, height)
	ihdr = append(ihdr, 8, 2, 0, 0, 0) // 8-bit RGB

	out := []byte("\x89PNG\r\n\x1a\n")
	out = binary.BigEndian.AppendUint32(out, uint32(len(ihdr)-4))
	out = append(out, ihdr...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(ihdr))
}

func TestProcessRejectsOversizedDimensions(t *testing.T) {
	for _, size := range [][2]uint32{{8001, 8000}, {100_000, 100_000}} {
		if _, err := Process(pngHeader(size[0], size[1]), "image/png"); !errors.Is(err, ErrTooLarge) {
			t.Errorf("%d x %d: err = %v, want ErrTooLarge", size[0], size[1], err)
		}
	}
	// Exactly at the limit passes the size check (and then fails on the missing pixel data).
	if err := checkDimensions(pngHeader(8000, 8000), "image/png"); err != nil {
		t.Errorf("8000 x 8000: %v", err)
	}
}

func TestProcessAcceptsA50MegapixelPhoto(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 8192, 6144)), nil); err != nil {
		t.Fatalf("encode: %v", err)
	}

	out, err := Process(buf.Bytes(), "image/jpeg")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("DecodeConfig: %v", err)
	}
	if cfg.Width != 8192 || cfg.Height != 6144 {
		t.Errorf("size = %d x %d, want 8192 x 6144", cfg.Width, cfg.Height)
	}
}
