package photo

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
)

// quadrantImage is split into 4 solid-color quadrants, large enough that each corner survives
// JPEG compression without bleeding into its neighbor.
func quadrantImage(w, h int) *image.NRGBA {
	colors := [4]color.NRGBA{
		{R: 255, A: 255},         // top-left: red
		{G: 255, A: 255},         // top-right: green
		{B: 255, A: 255},         // bottom-left: blue
		{R: 255, G: 255, A: 255}, // bottom-right: yellow
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := 0
			if x >= w/2 {
				idx++
			}
			if y >= h/2 {
				idx += 2
			}
			img.Set(x, y, colors[idx])
		}
	}
	return img
}

// dominantCorner classifies a pixel expected to be a strongly saturated primary/secondary color,
// tolerating the noise a lossy JPEG round trip introduces.
func dominantCorner(img image.Image, x, y int) string {
	r, g, b, _ := img.At(x, y).RGBA()
	r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
	high := func(v uint8) bool { return v > 180 }
	low := func(v uint8) bool { return v < 80 }
	switch {
	case high(r8) && low(g8) && low(b8):
		return "red"
	case low(r8) && high(g8) && low(b8):
		return "green"
	case low(r8) && low(g8) && high(b8):
		return "blue"
	case high(r8) && high(g8) && low(b8):
		return "yellow"
	case high(r8) && high(g8) && high(b8):
		return "white"
	default:
		return fmt.Sprintf("unclassified(%d,%d,%d)", r8, g8, b8)
	}
}

func TestProcessJPEGAppliesOrientationAndStripsExif(t *testing.T) {
	src := quadrantImage(24, 32) // TL=red TR=green BL=blue BR=yellow
	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatalf("jpeg.Encode: %v", err)
	}

	app1 := wrapAPP1(buildExifApp1(binary.LittleEndian, 6))
	withExif := append(append([]byte{0xFF, 0xD8}, app1...), plain.Bytes()[2:]...)

	out, err := Process(withExif, "image/jpeg")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if bytes.Contains(out, []byte("Exif")) {
		t.Error("expected the output to carry no EXIF data")
	}

	got, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("decode output: %v", err)
	}
	b := got.Bounds()
	if b.Dx() != 32 || b.Dy() != 24 {
		t.Fatalf("size = %dx%d, want 32x24 (rotated 90 CW)", b.Dx(), b.Dy())
	}

	// rotate90CW: new TL = old BL (blue), new TR = old TL (red),
	// new BL = old BR (yellow), new BR = old TR (green).
	w, h := b.Dx(), b.Dy()
	for _, c := range []struct {
		name string
		x, y int
		want string
	}{
		{"top-left", 0, 0, "blue"},
		{"top-right", w - 1, 0, "red"},
		{"bottom-left", 0, h - 1, "yellow"},
		{"bottom-right", w - 1, h - 1, "green"},
	} {
		if got := dominantCorner(got, c.x, c.y); got != c.want {
			t.Errorf("%s corner = %s, want %s", c.name, got, c.want)
		}
	}
}

func TestProcessPNGRoundTrip(t *testing.T) {
	src := quadrantImage(24, 32) // TL=red TR=green BL=blue BR=yellow
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}

	out, err := Process(buf.Bytes(), "image/png")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}

	got, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("decode output: %v", err)
	}
	b := got.Bounds()
	if b.Dx() != 24 || b.Dy() != 32 {
		t.Fatalf("size = %dx%d, want 24x32 (unchanged: PNG gets no orientation correction)", b.Dx(), b.Dy())
	}
	w, h := b.Dx(), b.Dy()
	if c := dominantCorner(got, 0, 0); c != "red" {
		t.Errorf("top-left = %s, want red", c)
	}
	if c := dominantCorner(got, w-1, h-1); c != "yellow" {
		t.Errorf("bottom-right = %s, want yellow", c)
	}
}

func TestProcessWebPRoundTrip(t *testing.T) {
	// testdata/sample.webp is a hand-made 16x16 lossless image (see docs/learning.md for how it
	// was generated): its left half is pure red, its right half is pure white.
	data, err := os.ReadFile("testdata/sample.webp")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	out, err := Process(data, "image/webp")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}

	got, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("decode output: %v", err)
	}
	b := got.Bounds()
	if b.Dx() != 16 || b.Dy() != 16 {
		t.Fatalf("size = %dx%d, want 16x16", b.Dx(), b.Dy())
	}
	if c := dominantCorner(got, 0, 0); c != "red" {
		t.Errorf("(0,0) = %s, want red", c)
	}
	if c := dominantCorner(got, b.Dx()-1, b.Dy()-1); c != "white" {
		t.Errorf("bottom-right = %s, want white", c)
	}
}

func TestProcessUnsupportedMimeType(t *testing.T) {
	if _, err := Process([]byte("not an image"), "image/gif"); err == nil {
		t.Fatal("expected an error for an unsupported mime type")
	}
}
