//go:build windows

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

const captionHeight = 34
const captionButtonWidth = 44

var removeWindowSubclass = commonControls.NewProc("RemoveWindowSubclass")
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
		result, _, _ := defaultSubclass.Call(hwnd, msg, wp, lp)
		if uint32(msg) == win.WM_GETMINMAXINFO && lp != 0 && uint32(win.GetWindowLong(win.HWND(hwnd), win.GWL_STYLE))&win.WS_THICKFRAME != 0 {
			monitor := win.MonitorFromWindow(win.HWND(hwnd), win.MONITOR_DEFAULTTONEAREST)
			info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
			if monitor != 0 && win.GetMonitorInfo(monitor, &info) {
				// The message points to Windows-owned memory. Copy it through the
				// Windows API instead of converting an integer to a Go pointer.
				var bounds win.MINMAXINFO
				copyWindowMemory.Call(uintptr(unsafe.Pointer(&bounds)), lp, unsafe.Sizeof(bounds))
				setMaximizedWorkArea(&bounds, info, windowFrameInsets(win.HWND(hwnd)))
				copyWindowMemory.Call(lp, uintptr(unsafe.Pointer(&bounds)), unsafe.Sizeof(bounds))
			}
		}
		return result
	})
}

// Measure the non-client frame at the window's DPI. Maximized outer bounds
// extend by this amount so the visible client reaches the work-area edges.
func windowFrameInsets(hwnd win.HWND) win.RECT {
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

func setMaximizedWorkArea(bounds *win.MINMAXINFO, monitor win.MONITORINFO, frame win.RECT) {
	work, screen := monitor.RcWork, monitor.RcMonitor
	if work.Right <= work.Left || work.Bottom <= work.Top {
		return
	}
	bounds.PtMaxPosition = win.POINT{X: work.Left - screen.Left + frame.Left, Y: work.Top - screen.Top + frame.Top}
	bounds.PtMaxSize = win.POINT{X: work.Right - work.Left + frame.Right - frame.Left, Y: work.Bottom - work.Top + frame.Bottom - frame.Top}
}

// captionButton returns the index of the system button under a logical
// coordinate, or -1 for the draggable area.
func captionButton(width, x int) int {
	if x < 0 || x >= width || x < width-3*captionButtonWidth {
		return -1
	}
	return (x - (width - 3*captionButtonWidth)) / captionButtonWidth
}

func removeSystemCaption(hwnd win.HWND) bool {
	style := uint32(win.GetWindowLong(hwnd, win.GWL_STYLE))
	win.SetWindowLong(hwnd, win.GWL_STYLE, int32(style&^win.WS_CAPTION))
	return win.SetWindowPos(hwnd, 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE|win.SWP_FRAMECHANGED)
}

func (d *desktop) installCustomTitleBar() error {
	mw := d.main.window
	layout, ok := mw.Layout().(*fillLayout)
	if !ok {
		return fmt.Errorf("custom caption requires the fill layout")
	}
	pressed := -1
	var lastClick time.Time
	var lastPoint win.POINT
	var bar *walk.CustomWidget
	var err error
	width := func() int {
		return bar.ClientBoundsPixels().Width * 96 / max(96, bar.DPI())
	}
	hit := func(x int) int {
		return captionButton(width(), x*96/max(96, bar.DPI()))
	}
	bar, err = walk.NewCustomWidget(mw, 0, func(c *walk.Canvas, _ walk.Rectangle) error {
		if d.r == nil || d.m == nil || bar == nil {
			return nil
		}
		p := titleBarPalette(d.m.settings.SnapshotPreferences().Theme)
		w := width()
		d.r.fill(c, rect{0, 0, w + 2, captionHeight}, hexColor(p.background), 0)
		if d.r.logo != nil {
			_ = c.DrawImageStretched(d.r.logo, wr(rect{12, 7, 20, 20}))
		}
		_ = c.DrawText("Caolis", d.r.font(14, false, false), hexColor(p.foreground), wr(rect{40, 0, 110, captionHeight}), walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
		maxIcon := "crop_square"
		if win.IsZoomed(mw.Handle()) {
			maxIcon = "filter_none"
		}
		for i, name := range []string{"remove", maxIcon, "close"} {
			b := rect{w - (3-i)*captionButtonWidth, 0, captionButtonWidth, captionHeight}
			if pressed == i {
				color := p.border
				if i == 2 {
					color = 0xb3261e
				}
				d.r.fill(c, b, hexColor(color), 0)
			}
			if glyph, ok := d.r.icons[name]; ok {
				_ = c.DrawText(string(glyph), d.r.font(18, false, true), hexColor(p.foreground), wr(b), walk.TextVCenter|walk.TextCenter|walk.TextSingleLine)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	bar.SetPaintMode(walk.PaintBuffered)
	bar.SetInvalidatesOnResize(true)
	if err = bar.SetMinMaxSize(walk.Size{Height: captionHeight}, walk.Size{Height: captionHeight}); err != nil {
		bar.Dispose()
		return err
	}
	toggleMax := func() {
		if win.IsZoomed(mw.Handle()) {
			win.ShowWindow(mw.Handle(), win.SW_RESTORE)
		} else {
			win.ShowWindow(mw.Handle(), win.SW_MAXIMIZE)
		}
		_ = bar.Invalidate()
	}
	bar.MouseDown().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton {
			return
		}
		if target := hit(x); target >= 0 {
			pressed = target
			win.SetCapture(bar.Handle())
			_ = bar.Invalidate()
			return
		}
		var point win.POINT
		if !win.GetCursorPos(&point) {
			return
		}
		now := time.Now()
		if !lastClick.IsZero() && now.Sub(lastClick) < 400*time.Millisecond &&
			abs32(point.X-lastPoint.X) < 5 && abs32(point.Y-lastPoint.Y) < 5 {
			lastClick = time.Time{}
			toggleMax()
			return
		}
		lastClick, lastPoint = now, point
		packed := uintptr(uint32(uint16(point.X)) | uint32(uint16(point.Y))<<16)
		win.ReleaseCapture()
		win.SendMessage(mw.Handle(), win.WM_NCLBUTTONDOWN, win.HTCAPTION, packed)
		var after win.POINT
		if win.GetCursorPos(&after) && (abs32(after.X-point.X) >= 5 || abs32(after.Y-point.Y) >= 5) {
			lastClick = time.Time{}
		}
	})
	bar.MouseUp().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton || pressed < 0 {
			return
		}
		target := pressed
		pressed = -1
		win.ReleaseCapture()
		_ = bar.Invalidate()
		if hit(x) != target || y < 0 || y*96/max(96, bar.DPI()) >= captionHeight {
			return
		}
		switch target {
		case 0:
			win.ShowWindow(mw.Handle(), win.SW_MINIMIZE)
		case 1:
			toggleMax()
		case 2:
			win.PostMessage(mw.Handle(), win.WM_CLOSE, 0, 0)
		}
	})
	if n, _, err := setSubclass.Call(uintptr(mw.Handle()), workAreaProc, 3, 0); n == 0 {
		bar.Dispose()
		return fmt.Errorf("install maximize handler: %v", err)
	}
	if !removeSystemCaption(mw.Handle()) {
		removeWindowSubclass.Call(uintptr(mw.Handle()), workAreaProc, 3)
		style := uint32(win.GetWindowLong(mw.Handle(), win.GWL_STYLE))
		win.SetWindowLong(mw.Handle(), win.GWL_STYLE, int32(style|win.WS_CAPTION))
		win.SetWindowPos(mw.Handle(), 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_FRAMECHANGED)
		bar.Dispose()
		return fmt.Errorf("could not update window frame")
	}
	d.caption = bar
	layout.caption = bar.Handle()
	mw.RequestLayout()
	return nil
}

func abs32(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}
