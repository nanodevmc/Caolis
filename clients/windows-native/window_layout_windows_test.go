//go:build windows

package main

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Test the real Walk layout without displaying a window or opening audio.
func TestCaptionAndCanvasFillWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	mw, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer mw.Dispose()
	// This test computes layouts directly; keep Walk's asynchronous layout
	// worker idle while the hidden form is constructed and disposed.
	mw.SetSuspended(true)
	if err := setFillLayout(mw); err != nil {
		t.Fatal(err)
	}
	d := &desktop{main: &surface{window: mw}}
	if err := d.installCustomTitleBar(); err != nil {
		t.Fatal(err)
	}
	canvas, err := walk.NewCustomWidget(mw, 0, func(*walk.Canvas, walk.Rectangle) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, visible := range []bool{true, false} {
		d.caption.SetVisible(visible)
		for _, size := range []walk.Size{{Width: 800, Height: 500}, {Width: 1200, Height: 720}, {Width: 1920, Height: 1080}} {
			layout := walk.CreateLayoutItemsForContainer(mw)
			layout.Geometry().ClientSize = size
			var caption, content walk.Rectangle
			for _, item := range layout.PerformLayout() {
				switch item.Item.Handle() {
				case d.caption.Handle():
					caption = item.Bounds
				case canvas.Handle():
					content = item.Bounds
				}
			}
			height := 0
			if visible {
				height = walk.IntFrom96DPI(captionHeight, max(96, layout.Context().DPI()))
				if caption != (walk.Rectangle{Width: size.Width, Height: height}) {
					t.Errorf("%v: caption bounds %+v", size, caption)
				}
			}
			if content != (walk.Rectangle{Y: height, Width: size.Width, Height: size.Height - height}) {
				t.Errorf("%v visible=%v: canvas bounds %+v", size, visible, content)
			}
		}
	}
	monitor := win.MonitorFromWindow(mw.Handle(), win.MONITOR_DEFAULTTONEAREST)
	info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
	if monitor == 0 || !win.GetMonitorInfo(monitor, &info) {
		t.Fatal("monitor information unavailable")
	}
	var expected, actual win.MINMAXINFO
	setMaximizedWorkArea(&expected, info)
	var pin runtime.Pinner
	pin.Pin(&actual)
	win.SendMessage(mw.Handle(), win.WM_GETMINMAXINFO, 0, uintptr(unsafe.Pointer(&actual)))
	pin.Unpin()
	if actual.PtMaxPosition != expected.PtMaxPosition || actual.PtMaxSize != expected.PtMaxSize {
		t.Fatalf("maximize handler: got %+v, want %+v", actual, expected)
	}
}

func TestMaximizeUsesMonitorWorkArea(t *testing.T) {
	monitor := win.MONITORINFO{
		RcMonitor: win.RECT{Left: -1920, Top: -100, Right: 0, Bottom: 980},
		RcWork:    win.RECT{Left: -1880, Top: -100, Right: 0, Bottom: 940},
	}
	var bounds win.MINMAXINFO
	setMaximizedWorkArea(&bounds, monitor)
	if bounds.PtMaxPosition != (win.POINT{X: 40, Y: 0}) || bounds.PtMaxSize != (win.POINT{X: 1880, Y: 1040}) {
		t.Fatalf("unexpected maximize bounds: %+v", bounds)
	}
}
