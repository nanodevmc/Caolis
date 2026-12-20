//go:build windows

package desktop

import (
	"runtime"
	"testing"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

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
		t.Fatal("custom caption did not replace the system caption")
	}
	if mw.Fullscreen() {
		t.Fatal("removing the caption made the window fullscreen")
	}
}
