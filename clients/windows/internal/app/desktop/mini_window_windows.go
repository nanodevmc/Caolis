//go:build windows

package desktop

import (
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/miniwindow"
)

func (d *desktop) beginMiniDrag(s *surface, physicalX, physicalY int) {
	b := s.widget.ClientBounds()
	w, h := d.logical(s.widget, b.Width, b.Height)
	x, y := d.logical(s.widget, physicalX, physicalY)
	cursor := win.POINT{X: int32(physicalX), Y: int32(physicalY)}
	if !win.ClientToScreen(s.widget.Handle(), &cursor) {
		return
	}
	if edge := miniwindow.ResizeEdge(x, y, w, h); edge != 0 {
		var bounds win.RECT
		if win.GetWindowRect(s.window.Handle(), &bounds) {
			s.miniResize = &miniwindow.ResizeState{Edge: edge, Bounds: bounds, Cursor: cursor}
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
	r := miniwindow.ResizeBounds(*s.miniResize, cursor, 300*dpi/96, 180*dpi/96, 500*dpi/96, 250*dpi/96)
	win.SetWindowPos(s.window.Handle(), 0, r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top, win.SWP_NOZORDER|win.SWP_NOACTIVATE)
}
