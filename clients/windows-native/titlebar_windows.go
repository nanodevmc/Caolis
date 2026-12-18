//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
)

const (
	dwmUseImmersiveDarkMode = 20
	dwmBorderColor          = 34
	dwmCaptionColor         = 35
	dwmTextColor            = 36
)

var setDwmWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

type captionPalette struct {
	background, foreground, border uint32
}

func titleBarPalette(theme string) captionPalette {
	switch theme {
	case "dark-ocean":
		return captionPalette{0x172128, 0xe1edf5, 0x2b414e}
	case "dark-violet":
		return captionPalette{0x211b29, 0xeee6fa, 0x40334d}
	case "dark-amber":
		return captionPalette{0x272015, 0xf8edda, 0x493b27}
	default:
		return captionPalette{0x191d17, 0xe9eee3, 0x30372b}
	}
}

// DWM expects COLORREF values in BGR byte order.
func captionColorRef(rgb uint32) uint32 {
	return (rgb>>16)&0xff | rgb&0xff00 | (rgb&0xff)<<16
}

// The caption colour attribute is supported on Windows 11. Older versions
// need a client-drawn caption to follow the selected application theme.
func applyTitleBarTheme(hwnd win.HWND, theme string) bool {
	if hwnd == 0 || setDwmWindowAttribute.Find() != nil {
		return false
	}
	set := func(attribute uintptr, value uint32) bool {
		result, _, _ := setDwmWindowAttribute.Call(uintptr(hwnd), attribute, uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
		runtime.KeepAlive(&value)
		return int32(result) >= 0
	}
	set(dwmUseImmersiveDarkMode, 1)
	p := titleBarPalette(theme)
	if !set(dwmCaptionColor, captionColorRef(p.background)) {
		return false
	}
	set(dwmTextColor, captionColorRef(p.foreground))
	set(dwmBorderColor, captionColorRef(p.border))
	return true
}
