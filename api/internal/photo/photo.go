// Package photo decodes an uploaded listing photo, corrects JPEG orientation, and re-encodes it
// as a plain JPEG for storage. Re-encoding is what strips EXIF/GPS/ICC metadata: the standard
// library's encoders never write any of it back, regardless of the source format.
package photo

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/webp"
)

// JPEGQuality is the quality used when re-encoding for storage
const JPEGQuality = 85

// OutputContentType is the content type Process always returns photos as
const OutputContentType = "image/jpeg"

// Process decodes data (one of image/jpeg, image/png, image/webp per mimeType), corrects
// orientation from the EXIF tag for JPEG input, and returns it re-encoded as a plain JPEG.
func Process(data []byte, mimeType string) ([]byte, error) {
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
