package windesktop

import "image"

// maskBits is the monochrome AND mask for a 32-bit icon.
// A set bit is a transparent pixel. Each row is DWORD-aligned, and the high bit is the left pixel.
func maskBits(img *image.RGBA) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	stride := ((w + 31) / 32) * 4
	bits := make([]byte, stride*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(b.Min.X+x, b.Min.Y+y).A != 0 {
				continue
			}
			bits[y*stride+x/8] |= 0x80 >> uint(x%8)
		}
	}
	return bits
}
