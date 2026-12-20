//go:build windows

package desktop

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"testing"

	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/miniwindow"
)

func TestMiniWindowIsTopmost(t *testing.T) {
	// Other GDI tests create and dispose windows on their own threads. Run the
	// Z-order check in a fresh process so their window state cannot affect it.
	if os.Getenv("CAOLIS_TOPMOST_TEST_CHILD") != "1" {
		binary, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "-test.run=^TestMiniWindowIsTopmost$", "-test.count=1")
		cmd.Env = append(os.Environ(), "CAOLIS_TOPMOST_TEST_CHILD=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated topmost check: %v\n%s", err, output)
		}
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// A native test window avoids starting Walk's asynchronous layout engine.
	// Show it outside the desktop without taking focus, as the mini player does.
	h := win.CreateWindowEx(win.WS_EX_TOOLWINDOW, class, nil, win.WS_POPUP,
		-20000, -20000, 100, 100, 0, 0, 0, nil)
	if h == 0 {
		t.Fatal("could not create the test window")
	}
	defer win.DestroyWindow(h)
	win.ShowWindow(h, win.SW_SHOWNOACTIVATE)
	// Window creation and visibility can leave messages pending on this
	// thread. Process them before checking the window's Z order.
	topmost := false
	for attempt := 0; attempt < 3 && !topmost; attempt++ {
		var message win.MSG
		for win.PeekMessage(&message, 0, 0, 0, win.PM_REMOVE) {
			win.TranslateMessage(&message)
			win.DispatchMessage(&message)
		}
		topmost = miniwindow.KeepOnTop(h)
	}
	if !topmost {
		ok := win.SetWindowPos(h, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOACTIVATE)
		t.Fatalf("could not set topmost: hwnd=%#x set=%t style=%#x error=%v", h, ok, uint32(win.GetWindowLong(h, win.GWL_EXSTYLE)), syscall.GetLastError())
	}
	if style := uint32(win.GetWindowLong(h, win.GWL_EXSTYLE)); style&win.WS_EX_TOPMOST == 0 {
		t.Fatalf("mini player is not topmost: %#x", style)
	}
}
