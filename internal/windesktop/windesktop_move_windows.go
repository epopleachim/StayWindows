//go:build windows

package windesktop

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/epopleachim/StayWindows/internal/place"
)

func (winBoundary) Move(id string, show place.Show, bounds place.Bounds, device string) error {
	hwnd, err := parseHWND(id)
	if err != nil {
		return err
	}
	plan, err := planMove(show, bounds, device, monitorFrames())
	if err != nil {
		return err
	}
	if plan.park {
		if err = setWindowPos(hwnd, plan.parkAt); err != nil {
			return err
		}
	}
	if err = setPlacement(hwnd, show, toWinRect(plan.workspace)); err != nil {
		return err
	}
	if !plan.position {
		return nil
	}
	return setWindowPos(hwnd, plan.screen)
}

func toWinRect(rc rect) winRect {
	return winRect{Left: int32(rc.Left), Top: int32(rc.Top), Right: int32(rc.Right), Bottom: int32(rc.Bottom)}
}

func setPlacement(hwnd windows.HWND, show place.Show, normal winRect) error {
	wp := winPlacement{
		Length:  uint32(unsafe.Sizeof(winPlacement{})),
		ShowCmd: showCmd(show),
		Normal:  normal,
	}
	return winCall(procSetWindowPlacement.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&wp))))
}

func showCmd(show place.Show) uint32 {
	switch show {
	case place.ShowMaximized:
		return windows.SW_SHOWMAXIMIZED
	case place.ShowMinimized:
		return windows.SW_SHOWMINIMIZED
	default:
		return windows.SW_SHOWNORMAL
	}
}

func setWindowPos(hwnd windows.HWND, b place.Bounds) error {
	return winCall(procSetWindowPos.Call(
		uintptr(hwnd), 0, u32(b.X), u32(b.Y), u32(b.W), u32(b.H), swpNoZOrder|swpNoActivate,
	))
}

func u32(v int) uintptr { return uintptr(int32(v)) }

func winCall(r, _ uintptr, err error) error {
	if r != 0 {
		return nil
	}
	if err != nil && err != syscall.Errno(0) {
		return err
	}
	return fmt.Errorf("windows call failed")
}
