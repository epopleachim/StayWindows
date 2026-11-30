package windesktop

import "unicode/utf16"

// textFrom returns the text in the first n UTF-16 code units.
// n is the count GetWindowTextW returns and does not include the terminator.
// Code units past n are not part of the text.
func textFrom(buf []uint16, n int) (string, bool) {
	if n <= 0 || n > len(buf) {
		return "", false
	}
	buf = buf[:n]
	for i, v := range buf {
		if v == 0 {
			buf = buf[:i]
			break
		}
	}
	return string(utf16.Decode(buf)), true
}
