package windesktop

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func opaquePixel(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()
			if alpha == 0xffff {
				return true
			}
		}
	}
	return false
}

func TestTrayLogoDecodes(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(trayLogo))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() < 32 || b.Dy() < 32 {
		t.Fatalf("logo bounds = %v", b)
	}
	_, _, _, alpha := img.At(b.Min.X, b.Min.Y).RGBA()
	if alpha != 0 {
		t.Fatal("backdrop pixel is opaque")
	}
	if !opaquePixel(img) {
		t.Fatal("mark has no opaque pixel")
	}
}
