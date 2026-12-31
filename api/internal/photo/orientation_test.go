package photo

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

// testImage is 2 pixels wide, 3 tall, with a distinct value in the red channel at every
// position, labelled by where it sits, so each transform's exact pixel movement can be checked.
func testImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 3))
	set := func(x, y int, r uint8) { img.Set(x, y, color.NRGBA{R: r, A: 255}) }
	set(0, 0, 10) // top-left
	set(1, 0, 20) // top-right
	set(0, 1, 30)
	set(1, 1, 40)
	set(0, 2, 50) // bottom-left
	set(1, 2, 60) // bottom-right
	return img
}

func redAt(img *image.NRGBA, x, y int) uint8 {
	r, _, _, _ := img.At(x, y).RGBA()
	return uint8(r >> 8)
}

func TestOrientationTransforms(t *testing.T) {
	// Source corners (2 wide x 3 tall): TL=10 TR=20 BL=50 BR=60.
	cases := []struct {
		name                           string
		transform                      func(*image.NRGBA) *image.NRGBA
		wantW, wantH                   int
		wantTL, wantTR, wantBL, wantBR uint8
	}{
		{"flipH", flipH, 2, 3, 20, 10, 60, 50},
		{"flipV", flipV, 2, 3, 50, 60, 10, 20},
		{"rotate180", rotate180, 2, 3, 60, 50, 20, 10},
		{"rotate90CW", rotate90CW, 3, 2, 50, 10, 60, 20},
		{"rotate270CW", rotate270CW, 3, 2, 20, 60, 10, 50},
		{"transpose", transpose, 3, 2, 10, 50, 20, 60},
		{"transverse", transverse, 3, 2, 60, 20, 50, 10},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dst := c.transform(testImage())
			w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
			if w != c.wantW || h != c.wantH {
				t.Fatalf("size = %dx%d, want %dx%d", w, h, c.wantW, c.wantH)
			}
			if got := redAt(dst, 0, 0); got != c.wantTL {
				t.Errorf("top-left = %d, want %d", got, c.wantTL)
			}
			if got := redAt(dst, w-1, 0); got != c.wantTR {
				t.Errorf("top-right = %d, want %d", got, c.wantTR)
			}
			if got := redAt(dst, 0, h-1); got != c.wantBL {
				t.Errorf("bottom-left = %d, want %d", got, c.wantBL)
			}
			if got := redAt(dst, w-1, h-1); got != c.wantBR {
				t.Errorf("bottom-right = %d, want %d", got, c.wantBR)
			}
		})
	}
}

func TestApplyOrientationDispatch(t *testing.T) {
	src := testImage()

	// Orientation 1 (and anything unrecognized) is a no-op.
	for _, o := range []int{1, 0, 99} {
		out := applyOrientation(src, o)
		if redAt(out.(*image.NRGBA), 0, 0) != 10 || out.Bounds().Dx() != 2 {
			t.Errorf("orientation %d: expected no transform", o)
		}
	}

	// Spot-check that a couple of real orientations are routed to the matching transform.
	if got := applyOrientation(src, 6).(*image.NRGBA); redAt(got, 0, 0) != 50 {
		t.Errorf("orientation 6: top-left = %d, want 50 (rotate90CW)", redAt(got, 0, 0))
	}
	if got := applyOrientation(src, 3).(*image.NRGBA); redAt(got, 0, 0) != 60 {
		t.Errorf("orientation 3: top-left = %d, want 60 (rotate180)", redAt(got, 0, 0))
	}
}

// ---- EXIF marker parsing ----

func buildExifApp1(order binary.ByteOrder, orientation uint16) []byte {
	var tiff bytes.Buffer
	if order == binary.LittleEndian {
		tiff.WriteString("II")
	} else {
		tiff.WriteString("MM")
	}
	_ = binary.Write(&tiff, order, uint16(42))
	_ = binary.Write(&tiff, order, uint32(8)) // IFD0 offset
	_ = binary.Write(&tiff, order, uint16(1)) // 1 entry
	_ = binary.Write(&tiff, order, uint16(0x0112))
	_ = binary.Write(&tiff, order, uint16(3)) // type SHORT
	_ = binary.Write(&tiff, order, uint32(1)) // count
	_ = binary.Write(&tiff, order, orientation)
	_ = binary.Write(&tiff, order, uint16(0)) // pad the 4-byte value slot
	_ = binary.Write(&tiff, order, uint32(0)) // next IFD offset: none

	return append([]byte("Exif\x00\x00"), tiff.Bytes()...)
}

func wrapAPP1(seg []byte) []byte {
	length := len(seg) + 2
	return append([]byte{0xFF, 0xE1, byte(length >> 8), byte(length)}, seg...)
}

func minimalJPEG(app1 []byte) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0xFF, 0xD8}) // SOI
	buf.Write(app1)
	buf.Write([]byte{0xFF, 0xDA, 0x00, 0x02}) // SOS stub; scan data is never reached by the parser
	return buf.Bytes()
}

func TestReadJPEGOrientation(t *testing.T) {
	cases := []struct {
		name        string
		order       binary.ByteOrder
		orientation uint16
	}{
		{"little-endian, orientation 6", binary.LittleEndian, 6},
		{"big-endian, orientation 8", binary.BigEndian, 8},
		{"orientation 1 (identity)", binary.LittleEndian, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := minimalJPEG(wrapAPP1(buildExifApp1(c.order, c.orientation)))
			if got := readJPEGOrientation(data); got != int(c.orientation) {
				t.Fatalf("got %d, want %d", got, c.orientation)
			}
		})
	}
}

func TestReadJPEGOrientationDefaultsWhenMissing(t *testing.T) {
	if got := readJPEGOrientation(minimalJPEG(nil)); got != 1 {
		t.Fatalf("no APP1: got %d, want 1", got)
	}
	if got := readJPEGOrientation([]byte{0x00, 0x01}); got != 1 {
		t.Fatalf("not a JPEG: got %d, want 1", got)
	}
}

func TestOrientationFromExifInvalid(t *testing.T) {
	cases := [][]byte{
		nil,
		[]byte("short"),
		append([]byte("NotExif\x00"), make([]byte, 8)...),
	}
	for i, seg := range cases {
		if _, ok := orientationFromExif(seg); ok {
			t.Errorf("case %d: expected ok=false", i)
		}
	}
}
