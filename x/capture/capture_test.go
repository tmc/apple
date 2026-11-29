//go:build darwin

package capture

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestGoImageFromCGImageNil(t *testing.T) {
	if _, err := GoImageFromCGImage(0, 0); err == nil {
		t.Fatal("GoImageFromCGImage(0, 0) = nil error, want error")
	}
}

func TestBGRAToRGBAValidation(t *testing.T) {
	validBuf := make([]byte, 4*4*4) // 4x4 BGRA

	tests := []struct {
		name        string
		buf         []byte
		width       int
		height      int
		bytesPerRow int
		cropTopPx   int
	}{
		{"negative cropTopPx", validBuf, 4, 4, 16, -1},
		{"cropTopPx equals height", validBuf, 4, 4, 16, 4},
		{"cropTopPx exceeds height", validBuf, 4, 4, 16, 10},
		{"zero width", validBuf, 0, 4, 16, 0},
		{"zero height", validBuf, 4, 0, 16, 0},
		{"small bytesPerRow", validBuf, 4, 4, 8, 0},
		{"short buffer", validBuf[:12], 4, 4, 16, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := bgraToRGBA(tt.buf, tt.width, tt.height, tt.bytesPerRow, tt.cropTopPx); err == nil {
				t.Fatalf("bgraToRGBA() = nil error, want error")
			}
		})
	}
}

func TestBGRAToRGBAConversionAndCrop(t *testing.T) {
	// 2x3 image with padded stride of 12 bytes/row (2*4=8 + 4 padding).
	const (
		width       = 2
		height      = 3
		bytesPerRow = 12
	)
	src := make([]byte, height*bytesPerRow)
	// Row 1, pixel 0: BGRA = (10, 20, 30, 255) -> RGBA = (30, 20, 10, 255)
	copy(src[1*bytesPerRow+0:], []byte{10, 20, 30, 255})
	// Row 2, pixel 1: BGRA = (40, 50, 60, 200) -> RGBA = (60, 50, 40, 200)
	copy(src[2*bytesPerRow+4:], []byte{40, 50, 60, 200})

	img, err := bgraToRGBA(src, width, height, bytesPerRow, 1)
	if err != nil {
		t.Fatalf("bgraToRGBA: %v", err)
	}
	if got := img.Bounds(); got != image.Rect(0, 0, 2, 2) {
		t.Fatalf("Bounds() = %v, want (0,0)-(2,2)", got)
	}
	if got, want := img.RGBAAt(0, 0), (color.RGBA{30, 20, 10, 255}); got != want {
		t.Fatalf("RGBAAt(0, 0) = %v, want %v", got, want)
	}
	if got, want := img.RGBAAt(1, 1), (color.RGBA{60, 50, 40, 200}); got != want {
		t.Fatalf("RGBAAt(1, 1) = %v, want %v", got, want)
	}
}

func TestImageHelpers(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 8, 8))
	b := image.NewRGBA(image.Rect(0, 0, 8, 8))
	b.SetRGBA(2, 2, color.RGBA{255, 0, 0, 255})

	diff := GenerateDiff(a, b)
	if diff.Bounds() != image.Rect(0, 0, 8, 8) {
		t.Fatalf("GenerateDiff bounds = %v, want 8x8", diff.Bounds())
	}

	scaled := ScaleImage(b, 0.5)
	if scaled.Bounds() != image.Rect(0, 0, 4, 4) {
		t.Fatalf("ScaleImage bounds = %v, want 4x4", scaled.Bounds())
	}

	pngBytes, err := EncodePNG(b)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(pngBytes)); err != nil {
		t.Fatalf("png.Decode: %v", err)
	}

	jpegBytes, err := EncodeJPEG(b, 80)
	if err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(jpegBytes)); err != nil {
		t.Fatalf("jpeg.Decode: %v", err)
	}
}
