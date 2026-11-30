//go:build windows

package windesktop

import (
	"bytes"
	"image"
	"image/png"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32            = windows.NewLazySystemDLL("gdi32.dll")
	procCreateDIB    = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap = gdi32.NewProc("CreateBitmap")
	procDeleteObject = gdi32.NewProc("DeleteObject")
	procCreateIcon   = user32.NewProc("CreateIconIndirect")
	procDestroyIcon  = user32.NewProc("DestroyIcon")
)

func trayIcon() (windows.Handle, error) {
	img, err := png.Decode(bytes.NewReader(trayLogo))
	if err != nil {
		return 0, err
	}
	return iconFromImage(img)
}

func iconFromImage(src image.Image) (windows.Handle, error) {
	const side = 32
	dst := scaleIcon(src, side)
	color, err := dibSection(dst)
	if err != nil {
		return 0, err
	}
	bits := maskBits(dst)
	mask, _, callErr := procCreateBitmap.Call(side, side, 1, 1, uintptr(unsafe.Pointer(&bits[0])))
	if mask == 0 {
		_, _, _ = procDeleteObject.Call(color)
		return 0, winCall(0, 0, callErr)
	}
	info := iconInfo{Icon: 1, XHotspot: 0, YHotspot: 0, Mask: windows.Handle(mask), Color: windows.Handle(color)}
	icon, _, callErr := procCreateIcon.Call(uintptr(unsafe.Pointer(&info)))
	_, _, _ = procDeleteObject.Call(color)
	_, _, _ = procDeleteObject.Call(mask)
	if icon == 0 {
		return 0, winCall(0, 0, callErr)
	}
	return windows.Handle(icon), nil
}

func scaleIcon(src image.Image, side int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			sx := sb.Min.X + x*sw/side
			sy := sb.Min.Y + y*sh/side
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func dibSection(img *image.RGBA) (uintptr, error) {
	bi := bitmapHeader(img.Bounds().Dx(), img.Bounds().Dy())
	var bits unsafe.Pointer
	hbmp, _, callErr := procCreateDIB.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == nil {
		if hbmp != 0 {
			_, _, _ = procDeleteObject.Call(hbmp)
		}
		return 0, winCall(0, 0, callErr)
	}
	pix := unsafe.Slice((*byte)(bits), img.Bounds().Dx()*img.Bounds().Dy()*4)
	copyBGRA(pix, img)
	return hbmp, nil
}

func copyBGRA(dst []byte, img *image.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			o := (y*w + x) * 4
			dst[o], dst[o+1], dst[o+2], dst[o+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
		}
	}
}

// bitmapInfoHeader matches BITMAPINFOHEADER. Height is negative so the DIB is top-down.
type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

func bitmapHeader(w, h int) bitmapInfoHeader {
	return bitmapInfoHeader{
		Size: 40, Width: int32(w), Height: -int32(h),
		Planes: 1, BitCount: 32, Compression: 0, SizeImage: uint32(w * h * 4),
		XPelsPerMeter: 0, YPelsPerMeter: 0, ClrUsed: 0, ClrImportant: 0,
	}
}

// iconInfo matches ICONINFO. The two bitmap handles are pointer-sized.
type iconInfo struct {
	Icon     int32
	XHotspot uint32
	YHotspot uint32
	Mask     windows.Handle
	Color    windows.Handle
}

var (
	_ [40 - unsafe.Sizeof(bitmapInfoHeader{})]byte
	_ [unsafe.Sizeof(bitmapInfoHeader{}) - 40]byte
)
