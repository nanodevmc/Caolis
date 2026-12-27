//go:build windows

package windowframe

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

type Palette struct {
	Background, Foreground, Border uint32
}

func Colors(theme string) Palette {
	switch theme {
	case "dark-ink":
		return Palette{0x191f2b, 0xf1f0eb, 0x354052}
	case "dark-ocean":
		return Palette{0x172128, 0xe1edf5, 0x2b414e}
	case "dark-violet":
		return Palette{0x211b29, 0xeee6fa, 0x40334d}
	case "dark-amber":
		return Palette{0x272015, 0xf8edda, 0x493b27}
	default:
		return Palette{0x191d17, 0xe9eee3, 0x30372b}
	}
}

// DWM expects COLORREF values in BGR byte order.
func ColorRef(rgb uint32) uint32 {
	return (rgb>>16)&0xff | rgb&0xff00 | (rgb&0xff)<<16
}

// The caption colour attribute is supported on Windows 11. Older versions
// need a client-drawn caption to follow the selected application theme.
func ApplyTheme(hwnd win.HWND, theme string) bool {
	if hwnd == 0 || setDwmWindowAttribute.Find() != nil {
		return false
	}
	set := func(attribute uintptr, value uint32) bool {
		result, _, _ := setDwmWindowAttribute.Call(uintptr(hwnd), attribute, uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
		runtime.KeepAlive(&value)
		return int32(result) >= 0
	}
	set(dwmUseImmersiveDarkMode, 1)
	p := Colors(theme)
	if !set(dwmCaptionColor, ColorRef(p.Background)) {
		return false
	}
	set(dwmTextColor, ColorRef(p.Foreground))
	set(dwmBorderColor, ColorRef(p.Border))
	return true
}
