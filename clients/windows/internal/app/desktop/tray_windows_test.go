//go:build windows

package desktop

import (
	"github.com/nanodevmc/caolis/internal/preferences"
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
	ui "github.com/nanodevmc/caolis/windows/internal/app/ui"
)

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

func TestClosingMainWindowKeepsTray(t *testing.T) {
	if win.FindWindow(syscall.StringToUTF16Ptr("Shell_TrayWnd"), nil) == 0 {
		t.Skip("Windows notification area is unavailable")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer window.Dispose()
	window.SetSuspended(true)
	data, err := ui.Assets.ReadFile("assets/caolis.ico")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "caolis.ico")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	icon, err := walk.NewIconFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer icon.Dispose()
	settings, err := preferences.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	d := &desktop{main: &surface{window: window}, icon: icon, m: &model.Model{Settings: settings}}
	d.setupTray()
	if d.tray == nil || !d.tray.Visible() {
		t.Fatal("notification icon was not shown")
	}
	defer d.tray.Dispose()
	window.Closing().Attach(func(cancel *bool, _ walk.CloseReason) { d.handleMainClosing(cancel) })
	if err = window.Close(); err != nil {
		t.Fatal(err)
	}
	if d.exiting || window.Visible() || !d.tray.Visible() {
		t.Fatal("closing the window did not leave the player in the tray")
	}
	// The form must still receive messages after the close was cancelled.
	if err = window.Close(); err != nil || d.exiting {
		t.Fatal("window was disposed instead of hidden")
	}
}
