//go:build windows

package main

import (
	"runtime"
	"syscall"
	"testing"

	"github.com/lxn/win"
)

func TestMiniWindowIsTopmost(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// A native test window avoids starting Walk's asynchronous layout engine.
	// Show it outside the desktop without taking focus, as the mini player does.
	h := win.CreateWindowEx(win.WS_EX_TOOLWINDOW, class, nil, win.WS_POPUP,
		-32000, -32000, 100, 100, 0, 0, 0, nil)
	if h == 0 {
		t.Fatal("could not create the test window")
	}
	defer win.DestroyWindow(h)
	win.ShowWindow(h, win.SW_SHOWNOACTIVATE)
	if !keepMiniOnTop(h) {
		t.Fatal("could not set the topmost window position")
	}
	if style := uint32(win.GetWindowLong(h, win.GWL_EXSTYLE)); style&win.WS_EX_TOPMOST == 0 {
		t.Fatalf("mini player is not topmost: %#x", style)
	}
}
