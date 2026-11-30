package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"
)

func TestTrayIconFile(t *testing.T) {
	images := iconPNGs(t, "staywindows.ico")
	want := []int{16, 32, 48, 64, 128, 256}
	if len(images) != len(want) {
		t.Fatalf("icon count %d, want %d", len(images), len(want))
	}
	for i, side := range want {
		img, err := png.Decode(bytes.NewReader(images[i]))
		if err != nil {
			t.Fatalf("size %d: %v", side, err)
		}
		if img.Bounds().Dx() != side || img.Bounds().Dy() != side {
			t.Fatalf("size %d bounds %v", side, img.Bounds())
		}
	}
	if !markColors(images[len(images)-1]) {
		t.Fatal("icon lost the navy field, the white panes, or the green arrow")
	}
}

func TestResourceObject(t *testing.T) {
	checkSyso(t, "rsrc_windows_amd64.syso", pe.IMAGE_FILE_MACHINE_AMD64, 0x03)
	checkSyso(t, "rsrc_windows_arm64.syso", pe.IMAGE_FILE_MACHINE_ARM64, 0x02)
}

func TestBuiltExecutableIcon(t *testing.T) {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		t.Skip("the amd64 executable icon is linked on windows/amd64")
	}
	bin := buildBinary(t)
	f, err := pe.Open(bin)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sect := f.Section(".rsrc")
	if sect == nil {
		t.Fatal("built executable has no .rsrc section")
	}
	data, err := sect.Data()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(firstIcon(t, data, sect.VirtualAddress), []byte("\x89PNG")) {
		t.Fatal("built executable icon is not the tray PNG")
	}
	oh, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok {
		t.Fatal("optional header")
	}
	if oh.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI {
		t.Fatalf("subsystem %d, want Windows GUI", oh.Subsystem)
	}
}

func checkSyso(t *testing.T, path string, machine, reloc uint16) {
	t.Helper()
	f, err := pe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if f.Machine != machine {
		t.Fatalf("%s machine %#x, want %#x", path, f.Machine, machine)
	}
	sect := f.Section(".rsrc")
	if sect == nil || sect.NumberOfRelocations != 7 {
		t.Fatalf("%s .rsrc relocations missing", path)
	}
	for _, rel := range sect.Relocs {
		if rel.Type != reloc || rel.SymbolTableIndex != 0 {
			t.Fatalf("%s reloc type %#x symbol %d", path, rel.Type, rel.SymbolTableIndex)
		}
	}
	data, err := sect.Data()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(firstIcon(t, data, 0), []byte("\x89PNG")) {
		t.Fatalf("%s icon payload is not a PNG", path)
	}
}

func iconPNGs(t *testing.T, path string) [][]byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) < 6 || binary.LittleEndian.Uint16(body[0:2]) != 0 || binary.LittleEndian.Uint16(body[2:4]) != 1 {
		t.Fatalf("%s is not an icon file", path)
	}
	count := int(binary.LittleEndian.Uint16(body[4:6]))
	images := make([][]byte, 0, count)
	for i := 0; i < count; i++ {
		entry := 6 + i*16
		if entry+16 > len(body) {
			t.Fatalf("%s truncated directory", path)
		}
		size := int(binary.LittleEndian.Uint32(body[entry+8 : entry+12]))
		off := int(binary.LittleEndian.Uint32(body[entry+12 : entry+16]))
		if off < 0 || size < 8 || off+size > len(body) {
			t.Fatalf("%s bad image entry %d", path, i)
		}
		images = append(images, body[off:off+size])
	}
	return images
}

func firstIcon(t *testing.T, section []byte, sectionRVA uint32) []byte {
	t.Helper()
	off := dataEntry(t, section, 3)
	if off+8 > len(section) {
		t.Fatal("icon data entry truncated")
	}
	rva := binary.LittleEndian.Uint32(section[off:])
	size := binary.LittleEndian.Uint32(section[off+4:])
	start := int(rva - sectionRVA)
	end := start + int(size)
	if start < 0 || end > len(section) {
		t.Fatalf("icon RVA %#x size %d outside section", rva, size)
	}
	return section[start:end]
}

func dataEntry(t *testing.T, section []byte, kind uint32) int {
	t.Helper()
	typeOff := dirOffset(t, section, 0, kind)
	idOff := dirOffset(t, section, typeOff, 0)
	return dirOffset(t, section, idOff, 0x0409)
}

func dirOffset(t *testing.T, section []byte, dir int, id uint32) int {
	t.Helper()
	if dir < 0 || dir+16 > len(section) {
		t.Fatal("resource directory truncated")
	}
	count := int(binary.LittleEndian.Uint16(section[dir+12:])) + int(binary.LittleEndian.Uint16(section[dir+14:]))
	base := dir + 16
	for i := 0; i < count; i++ {
		entry := base + i*8
		if entry+8 > len(section) {
			t.Fatal("resource entry truncated")
		}
		got := binary.LittleEndian.Uint32(section[entry:])
		// A zero id selects the first entry. Resource ids start at 1.
		if id != 0 && got != id {
			continue
		}
		off := binary.LittleEndian.Uint32(section[entry+4:])
		return int(off & 0x7fffffff)
	}
	t.Fatalf("resource id %d missing", id)
	return 0
}

func markColors(pngBytes []byte) bool {
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return false
	}
	return hasColor(img, navyPixel) && hasColor(img, whitePane) && hasColor(img, greenArrow)
}

func hasColor(img image.Image, match func(red, green, blue uint32) bool) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			red, green, blue, _ := img.At(x, y).RGBA()
			if match(red>>8, green>>8, blue>>8) {
				return true
			}
		}
	}
	return false
}

func navyPixel(red, green, blue uint32) bool {
	return blue > red && blue > 40 && red < 80
}

func whitePane(red, green, blue uint32) bool {
	return red > 240 && green > 240 && blue > 240
}

func greenArrow(red, green, blue uint32) bool {
	return green > 180 && green > red+40 && green > blue+40
}
