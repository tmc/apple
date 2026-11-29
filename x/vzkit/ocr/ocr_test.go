//go:build darwin

package ocr

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// renderText draws s in black on a white background and returns the image. The
// basicfont glyphs are upscaled with nearest-neighbor so the characters are
// large enough for Vision's recognizer to read reliably, keeping the fixture
// generated in-code rather than a committed binary asset.
func renderText(t *testing.T, s string) image.Image {
	t.Helper()
	const scale = 6
	small := image.NewRGBA(image.Rect(0, 0, len(s)*7+20, 20))
	draw.Draw(small, small.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	d := &font.Drawer{
		Dst:  small,
		Src:  image.NewUniform(color.Black),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(10, 14),
	}
	d.DrawString(s)

	big := image.NewRGBA(image.Rect(0, 0, small.Bounds().Dx()*scale, small.Bounds().Dy()*scale))
	for y := 0; y < big.Bounds().Dy(); y++ {
		for x := 0; x < big.Bounds().Dx(); x++ {
			big.Set(x, y, small.At(x/scale, y/scale))
		}
	}
	return big
}

func TestRecognizeText(t *testing.T) {
	svc := NewService(false)
	obs, err := svc.RecognizeText(renderText(t, "Continue Install"))
	if err != nil {
		t.Fatalf("RecognizeText: %v", err)
	}
	if len(obs) == 0 {
		t.Fatal("no text recognized")
	}
	x, y, found := svc.FindText(renderText(t, "Continue Install"), "Install")
	if !found {
		t.Fatal("FindText did not locate needle")
	}
	if x <= 0 || y <= 0 {
		t.Errorf("FindText returned non-positive center (%v, %v)", x, y)
	}
}

// TestRecognizeTextRepeated exercises service calls, including the fast retry
// when needed. It does not require every accurate attempt to succeed.
func TestRecognizeTextRepeated(t *testing.T) {
	if testing.Short() {
		t.Skip("repeated Vision requests are slow")
	}
	const iterations = 100
	img := renderText(t, "Continue Install")
	svc := NewService(false)

	fails := 0
	for i := 0; i < iterations; i++ {
		obs, err := svc.RecognizeText(img)
		if err != nil || len(obs) == 0 {
			fails++
			t.Logf("iter %d: err=%v obs=%d", i, err, len(obs))
		}
	}
	if fails > 0 {
		t.Errorf("RecognizeText failed %d/%d times", fails, iterations)
	}
}
