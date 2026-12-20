//go:build windows

package desktop

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

var editHost *desktop
var commonControls = syscall.NewLazyDLL("comctl32.dll")
var setSubclass = commonControls.NewProc("SetWindowSubclass")
var defaultSubclass = commonControls.NewProc("DefSubclassProc")
var windowTheme = syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")

// Handle the edit control's notifications at its canvas parent.
var editHostProc = syscall.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
	d := editHost
	if d != nil && d.edit != nil && d.main != nil && d.main.widget != nil && win.HWND(hwnd) == d.main.widget.Handle() {
		switch uint32(msg) {
		case win.WM_CTLCOLOREDIT, win.WM_CTLCOLORSTATIC:
			if win.HWND(lp) == d.edit.Handle() && d.editBrush != 0 {
				p := colorscheme.Colors(d.editTheme)
				win.SetTextColor(win.HDC(wp), win.COLORREF(p["text"]))
				win.SetBkColor(win.HDC(wp), win.COLORREF(p["surface2"]))
				return uintptr(d.editBrush)
			}
		case win.WM_COMMAND:
			if win.HWND(lp) == d.edit.Handle() && win.HIWORD(uint32(wp)) == win.EN_CHANGE && !d.settingEdit && d.m != nil {
				d.queueEditSearch()
			}
		}
	}
	r, _, _ := defaultSubclass.Call(hwnd, msg, wp, lp)
	return r
})

// Some edit input paths do not reflect EN_CHANGE through the reparented Walk
// control. Observe the control itself as well, after its default processing.
var editControlProc = syscall.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
	r, _, _ := defaultSubclass.Call(hwnd, msg, wp, lp)
	switch uint32(msg) {
	case win.WM_CHAR, win.WM_KEYUP, win.WM_PASTE, win.WM_CUT, win.WM_CLEAR, win.WM_UNDO, win.WM_SETTEXT, 0x010E, 0x010F:
		if d := editHost; d != nil && d.edit != nil && win.HWND(hwnd) == d.edit.Handle() {
			d.queueEditSearch()
		}
	}
	return r
})

func (d *desktop) queueEditSearch() {
	if d.searchQueued || d.settingEdit || d.exiting || d.m == nil {
		return
	}
	d.searchQueued = true
	d.main.window.Synchronize(func() {
		d.searchQueued = false
		if d.exiting || d.edit == nil || !d.edit.Visible() {
			return
		}
		if query := d.edit.Text(); query != d.m.Query {
			d.m.Search(query)
		}
	})
}

func installEditHost(d *desktop) error {
	n, _, err := setSubclass.Call(uintptr(d.main.widget.Handle()), editHostProc, 1, 0)
	if n == 0 {
		return fmt.Errorf("install edit host: %v", err)
	}
	n, _, err = setSubclass.Call(uintptr(d.edit.Handle()), editControlProc, 2, 0)
	if n == 0 {
		return fmt.Errorf("install edit control: %v", err)
	}
	empty, _ := syscall.UTF16PtrFromString("")
	windowTheme.Call(uintptr(d.edit.Handle()), uintptr(unsafe.Pointer(empty)), uintptr(unsafe.Pointer(empty)))
	style := uint32(win.GetWindowLong(d.edit.Handle(), win.GWL_STYLE))
	win.SetWindowLong(d.edit.Handle(), win.GWL_STYLE, int32(style&^win.WS_BORDER))
	ex := uint32(win.GetWindowLong(d.edit.Handle(), win.GWL_EXSTYLE))
	win.SetWindowLong(d.edit.Handle(), win.GWL_EXSTYLE, int32(ex&^win.WS_EX_CLIENTEDGE))
	return nil
}
