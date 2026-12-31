// Package photo decodes an uploaded listing photo, corrects JPEG orientation, and re-encodes it
// as a plain JPEG for storage. Re-encoding is what strips EXIF/GPS/ICC metadata: the standard
// library's encoders never write any of it back, regardless of the source format.
package photo

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/webp"
)

// JPEGQuality is the quality used when re-encoding for storage
const JPEGQuality = 85

// OutputContentType is the content type Process always returns photos as
const OutputContentType = "image/jpeg"

// MaxPixels caps width x height of an image before it is decoded. A small file can declare huge
// dimensions, and decoding needs several bytes per pixel. 64 million leaves room for 50 MP
// phone cameras (8192 x 6144).
const MaxPixels = 64_000_000

// ErrTooLarge means the image has more than MaxPixels pixels
var ErrTooLarge = errors.New("photo: image dimensions are too large")

// Process decodes data (one of image/jpeg, image/png, image/webp per mimeType), corrects
// orientation from the EXIF tag for JPEG input, and returns it re-encoded as a plain JPEG.
func Process(data []byte, mimeType string) ([]byte, error) {
	if err := checkDimensions(data, mimeType); err != nil {
		return nil, err
	}
	img, err := decode(data, mimeType)
	if err != nil {
		return nil, fmt.Errorf("photo: decode: %w", err)
	}

	if mimeType == "image/jpeg" {
		img = applyOrientation(img, readJPEGOrientation(data))
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: JPEGQuality}); err != nil {
		return nil, fmt.Errorf("photo: encode: %w", err)
	}
	return buf.Bytes(), nil
}

// checkDimensions reads only the image header, so no pixel memory is allocated
func checkDimensions(data []byte, mimeType string) error {
	var decodeConfig func(io.Reader) (image.Config, error)
	switch mimeType {
	case "image/jpeg":
		decodeConfig = jpeg.DecodeConfig
	case "image/png":
		decodeConfig = png.DecodeConfig
	case "image/webp":
		decodeConfig = webp.DecodeConfig
	default:
		return fmt.Errorf("photo: unsupported mime type %q", mimeType)
	}
	cfg, err := decodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("photo: read header: %w", err)
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return ErrTooLarge
	}
	return nil
}

func decode(data []byte, mimeType string) (image.Image, error) {
	switch mimeType {
	case "image/jpeg":
		return jpeg.Decode(bytes.NewReader(data))
	case "image/png":
		return png.Decode(bytes.NewReader(data))
	case "image/webp":
		return webp.Decode(bytes.NewReader(data))
	default:
		return nil, fmt.Errorf("unsupported mime type %q", mimeType)
	}
}
