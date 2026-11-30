package windesktop

import (
	"image"
	"image/color"
	"testing"
)

func TestMaskBitsKeepsTransparentClear(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	img.SetRGBA(0, 0, color.RGBA{})
	img.SetRGBA(1, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	bits := maskBits(img)
	if len(bits) < 1 || bits[0]&0x80 == 0 {
		t.Fatal("transparent pixel was not masked")
	}
	if bits[0]&0x40 != 0 {
		t.Fatal("opaque pixel was masked")
	}
}
