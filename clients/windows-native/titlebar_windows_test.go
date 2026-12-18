//go:build windows

package main

import (
	"runtime"
	"testing"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

func TestTitleBarPalette(t *testing.T) {
	if got := captionColorRef(0x123456); got != 0x563412 {
		t.Fatalf("COLORREF = %#x", got)
	}
	seen := map[captionPalette]bool{}
	for _, theme := range []string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"} {
		p := titleBarPalette(theme)
		if p.background == 0 || p.foreground == 0 || seen[p] {
			t.Fatalf("invalid or duplicate palette for %s: %+v", theme, p)
		}
		seen[p] = true
	}
	if titleBarPalette("unknown") != titleBarPalette("dark-lime") {
		t.Fatal("unknown themes should use the default palette")
	}
}

func TestCaptionButtons(t *testing.T) {
	const width = 720
	for _, tc := range []struct{ x, want int }{
		{-1, -1}, {0, -1}, {width - 3*captionButtonWidth - 1, -1},
		{width - 3*captionButtonWidth, 0}, {width - 2*captionButtonWidth, 1},
		{width - captionButtonWidth, 2}, {width - 1, 2}, {width, -1},
	} {
		if got := captionButton(width, tc.x); got != tc.want {
			t.Errorf("captionButton(%d, %d) = %d, want %d", width, tc.x, got, tc.want)
		}
	}
}

// Exercise the Windows 10 fallback without showing a window or opening audio.
func TestCustomCaptionFrame(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	mw, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer mw.Dispose()
	mw.SetSuspended(true)
	if err := setFillLayout(mw); err != nil {
		t.Fatal(err)
	}
	d := &desktop{main: &surface{window: mw}}
	if err := d.installCustomTitleBar(); err != nil {
		t.Fatal(err)
	}
	if d.caption == nil || uint32(win.GetWindowLong(mw.Handle(), win.GWL_STYLE))&win.WS_CAPTION != 0 {
		t.Fatal("custom caption did not replace the native caption")
	}
	if mw.Fullscreen() {
		t.Fatal("removing the caption made the window fullscreen")
	}
}
