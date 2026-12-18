//go:build windows

package main

import (
	"runtime"
	"testing"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

func TestMiniWindowIsTopmost(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Dispose()
	configureMiniWindow(w)
	if style := uint32(win.GetWindowLong(w.Handle(), win.GWL_EXSTYLE)); style&win.WS_EX_TOPMOST == 0 {
		t.Fatalf("mini player is not topmost: %#x", style)
	}
}
