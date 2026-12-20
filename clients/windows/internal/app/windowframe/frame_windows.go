//go:build windows

package windowframe

import (
	"syscall"
	"unsafe"

	"github.com/lxn/win"
)

var controls = syscall.NewLazyDLL("comctl32.dll")
var defSubclass = controls.NewProc("DefSubclassProc")
var setSubclass = controls.NewProc("SetWindowSubclass")

const Height = 34
const ButtonWidth = 44

var removeWindowSubclass = controls.NewProc("RemoveWindowSubclass")
var copyWindowMemory = syscall.NewLazyDLL("kernel32.dll").NewProc("RtlMoveMemory")
var adjustWindowRectForDPI = syscall.NewLazyDLL("user32.dll").NewProc("AdjustWindowRectExForDpi")
var adjustWindowRect = syscall.NewLazyDLL("user32.dll").NewProc("AdjustWindowRectEx")
var workAreaProc uintptr

// Borderless captions need explicit work-area bounds when maximized. Leave
// full-screen mode alone so F11 can still use the whole monitor.
func init() {
	workAreaProc = syscall.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
		if uint32(msg) == win.WM_NCDESTROY {
			removeWindowSubclass.Call(hwnd, workAreaProc, id)
		}
		result, _, _ := defSubclass.Call(hwnd, msg, wp, lp)
		if uint32(msg) == win.WM_GETMINMAXINFO && lp != 0 && uint32(win.GetWindowLong(win.HWND(hwnd), win.GWL_STYLE))&win.WS_THICKFRAME != 0 {
			monitor := win.MonitorFromWindow(win.HWND(hwnd), win.MONITOR_DEFAULTTONEAREST)
			info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
			if monitor != 0 && win.GetMonitorInfo(monitor, &info) {
				// The message points to Windows-owned memory. Copy it through the
				// Windows API instead of converting an integer to a Go pointer.
				var bounds win.MINMAXINFO
				copyWindowMemory.Call(uintptr(unsafe.Pointer(&bounds)), lp, unsafe.Sizeof(bounds))
				SetMaximizedWorkArea(&bounds, info, Insets(win.HWND(hwnd)))
				copyWindowMemory.Call(lp, uintptr(unsafe.Pointer(&bounds)), unsafe.Sizeof(bounds))
			}
		}
		return result
	})
}

// Measure the non-client frame at the window's DPI. Maximized outer bounds
// extend by this amount so the visible client reaches the work-area edges.
func Insets(hwnd win.HWND) win.RECT {
	style := uint32(win.GetWindowLong(hwnd, win.GWL_STYLE)) &^ (win.WS_MAXIMIZE | win.WS_MINIMIZE)
	exStyle := uint32(win.GetWindowLong(hwnd, win.GWL_EXSTYLE))
	dpi := win.GetDpiForWindow(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	var frame win.RECT
	if adjustWindowRectForDPI.Find() == nil {
		ok, _, _ := adjustWindowRectForDPI.Call(uintptr(unsafe.Pointer(&frame)), uintptr(style), 0, uintptr(exStyle), uintptr(dpi))
		if ok != 0 {
			return frame
		}
	}
	frame = win.RECT{}
	if adjustWindowRect.Find() == nil {
		adjustWindowRect.Call(uintptr(unsafe.Pointer(&frame)), uintptr(style), 0, uintptr(exStyle))
	}
	return frame
}

func SetMaximizedWorkArea(bounds *win.MINMAXINFO, monitor win.MONITORINFO, frame win.RECT) {
	work, screen := monitor.RcWork, monitor.RcMonitor
	if work.Right <= work.Left || work.Bottom <= work.Top {
		return
	}
	bounds.PtMaxPosition = win.POINT{X: work.Left - screen.Left + frame.Left, Y: work.Top - screen.Top + frame.Top}
	bounds.PtMaxSize = win.POINT{X: work.Right - work.Left + frame.Right - frame.Left, Y: work.Bottom - work.Top + frame.Bottom - frame.Top}
}

// Button returns the index of the system button under a logical
// coordinate, or -1 for the draggable area.
func Button(width, x int) int {
	if x < 0 || x >= width || x < width-3*ButtonWidth {
		return -1
	}
	return (x - (width - 3*ButtonWidth)) / ButtonWidth
}

func RemoveCaption(hwnd win.HWND) bool {
	style := uint32(win.GetWindowLong(hwnd, win.GWL_STYLE))
	win.SetWindowLong(hwnd, win.GWL_STYLE, int32(style&^win.WS_CAPTION))
	return win.SetWindowPos(hwnd, 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE|win.SWP_FRAMECHANGED)
}

func InstallWorkAreaHandler(hwnd win.HWND) bool {
	n, _, _ := setSubclass.Call(uintptr(hwnd), workAreaProc, 3, 0)
	return n != 0
}
func RemoveWorkAreaHandler(hwnd win.HWND) {
	removeWindowSubclass.Call(uintptr(hwnd), workAreaProc, 3)
}
