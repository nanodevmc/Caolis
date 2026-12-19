//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Place a newly opened mini player inside the main window's monitor work area.
// Subsequent openings retain the position chosen by the user.
func miniInitialBounds(area win.RECT, width, height, margin int32) win.RECT {
	x := max(area.Left, area.Right-width-margin)
	y := max(area.Top, area.Bottom-height-margin)
	return win.RECT{Left: x, Top: y, Right: x + width, Bottom: y + height}
}

func placeMiniWindow(mini, main win.HWND, dpi int) {
	monitor := win.MonitorFromWindow(main, win.MONITOR_DEFAULTTONEAREST)
	info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
	var bounds win.RECT
	if monitor == 0 || !win.GetMonitorInfo(monitor, &info) || !win.GetWindowRect(mini, &bounds) {
		return
	}
	r := miniInitialBounds(info.RcWork, bounds.Right-bounds.Left, bounds.Bottom-bounds.Top, int32(20*max(96, dpi)/96))
	win.SetWindowPos(mini, 0, r.Left, r.Top, 0, 0, win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)
}

var (
	createRoundRegion = syscall.NewLazyDLL("gdi32.dll").NewProc("CreateRoundRectRgn")
	setWindowRegion   = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowRgn")
)

type miniResizeState struct {
	edge   int
	bounds win.RECT
	cursor win.POINT
}

// The mini player has its own close button and can be moved by dragging any
// non-interactive area. Keep it out of the taskbar alongside the main window.
func configureMiniWindow(w *walk.MainWindow) {
	h := w.Handle()
	style := uint32(win.GetWindowLong(h, win.GWL_STYLE))
	style &^= win.WS_CAPTION | win.WS_THICKFRAME | win.WS_SYSMENU | win.WS_MINIMIZEBOX | win.WS_MAXIMIZEBOX
	style |= win.WS_POPUP
	win.SetWindowLong(h, win.GWL_STYLE, int32(style))
	ex := uint32(win.GetWindowLong(h, win.GWL_EXSTYLE)) | win.WS_EX_TOOLWINDOW
	win.SetWindowLong(h, win.GWL_EXSTYLE, int32(ex))
	win.SetWindowPos(h, 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE|win.SWP_FRAMECHANGED)
	keepMiniOnTop(h)
}

// Keep the floating player above ordinary windows without stealing focus.
func keepMiniOnTop(h win.HWND) bool {
	for attempt := 0; attempt < 20; attempt++ {
		win.SetWindowPos(h, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOACTIVATE)
		if uint32(win.GetWindowLong(h, win.GWL_EXSTYLE))&win.WS_EX_TOPMOST != 0 {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

func shapeMiniWindow(h win.HWND, dpi int) {
	var bounds win.RECT
	if !win.GetWindowRect(h, &bounds) || bounds.Right <= bounds.Left || bounds.Bottom <= bounds.Top {
		return
	}
	w, height := bounds.Right-bounds.Left, bounds.Bottom-bounds.Top
	diameter := max(1, 36*dpi/96)
	region, _, _ := createRoundRegion.Call(0, 0, uintptr(w+1), uintptr(height+1), uintptr(diameter), uintptr(diameter))
	if region == 0 {
		return
	}
	// Windows owns the region after a successful SetWindowRgn.
	if ok, _, _ := setWindowRegion.Call(uintptr(h), region, 1); ok == 0 {
		win.DeleteObject(win.HGDIOBJ(region))
	}
}

func miniResizeEdge(x, y, width, height int) int {
	const border = 8
	left, right := x < border, x >= width-border
	top, bottom := y < border, y >= height-border
	switch {
	case left && top:
		return win.HTTOPLEFT
	case right && top:
		return win.HTTOPRIGHT
	case left && bottom:
		return win.HTBOTTOMLEFT
	case right && bottom:
		return win.HTBOTTOMRIGHT
	case left:
		return win.HTLEFT
	case right:
		return win.HTRIGHT
	case top:
		return win.HTTOP
	case bottom:
		return win.HTBOTTOM
	}
	return 0
}

func miniResizeBounds(s miniResizeState, cursor win.POINT, minW, minH, maxW, maxH int32) win.RECT {
	r := s.bounds
	dx, dy := cursor.X-s.cursor.X, cursor.Y-s.cursor.Y
	switch s.edge {
	case win.HTLEFT, win.HTTOPLEFT, win.HTBOTTOMLEFT:
		r.Left = min(r.Right-minW, max(r.Right-maxW, r.Left+dx))
	case win.HTRIGHT, win.HTTOPRIGHT, win.HTBOTTOMRIGHT:
		r.Right = max(r.Left+minW, min(r.Left+maxW, r.Right+dx))
	}
	switch s.edge {
	case win.HTTOP, win.HTTOPLEFT, win.HTTOPRIGHT:
		r.Top = min(r.Bottom-minH, max(r.Bottom-maxH, r.Top+dy))
	case win.HTBOTTOM, win.HTBOTTOMLEFT, win.HTBOTTOMRIGHT:
		r.Bottom = max(r.Top+minH, min(r.Top+maxH, r.Bottom+dy))
	}
	return r
}

func (d *desktop) beginMiniDrag(s *surface, physicalX, physicalY int) {
	b := s.widget.ClientBounds()
	w, h := d.logical(s.widget, b.Width, b.Height)
	x, y := d.logical(s.widget, physicalX, physicalY)
	cursor := win.POINT{X: int32(physicalX), Y: int32(physicalY)}
	if !win.ClientToScreen(s.widget.Handle(), &cursor) {
		return
	}
	if edge := miniResizeEdge(x, y, w, h); edge != 0 {
		var bounds win.RECT
		if win.GetWindowRect(s.window.Handle(), &bounds) {
			s.miniResize = &miniResizeState{edge: edge, bounds: bounds, cursor: cursor}
			win.SetCapture(s.widget.Handle())
		}
		return
	}
	point := uintptr(uint32(uint16(cursor.X)) | uint32(uint16(cursor.Y))<<16)
	win.ReleaseCapture()
	win.SendMessage(s.window.Handle(), win.WM_NCLBUTTONDOWN, win.HTCAPTION, point)
}

func (d *desktop) resizeMini(s *surface, x, y int) {
	cursor := win.POINT{X: int32(x), Y: int32(y)}
	if s.miniResize == nil || !win.ClientToScreen(s.widget.Handle(), &cursor) {
		return
	}
	dpi := int32(max(96, s.widget.DPI()))
	r := miniResizeBounds(*s.miniResize, cursor, 300*dpi/96, 180*dpi/96, 500*dpi/96, 250*dpi/96)
	win.SetWindowPos(s.window.Handle(), 0, r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top, win.SWP_NOZORDER|win.SWP_NOACTIVATE)
}
