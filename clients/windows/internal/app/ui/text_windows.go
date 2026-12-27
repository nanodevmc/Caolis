//go:build windows

package ui

import (
	"syscall"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

type nativeFontKey struct {
	size, dpi  int
	bold, icon bool
}

// Draw with grayscale antialiasing. ClearType's coloured subpixels are
// conspicuous on dark surfaces and when the window moves between monitors.
func (r *Renderer) drawText(c *walk.Canvas, text string, size int, bold, icon bool, color walk.Color, box Rect, flags walk.DrawTextFormat) {
	if text == "" || box.W <= 0 || box.H <= 0 {
		return
	}
	dpi := max(96, c.DPI())
	key := nativeFontKey{max(7, size), dpi, bold, icon}
	font := r.nativeFonts[key]
	if font == 0 {
		var lf win.LOGFONT
		lf.LfHeight = -int32(walk.IntFrom96DPI(key.size, dpi))
		lf.LfWeight = win.FW_NORMAL
		if bold {
			lf.LfWeight = win.FW_BOLD
		}
		lf.LfCharSet = win.DEFAULT_CHARSET
		lf.LfOutPrecision = win.OUT_TT_PRECIS
		lf.LfClipPrecision = win.CLIP_DEFAULT_PRECIS
		lf.LfQuality = win.ANTIALIASED_QUALITY
		lf.LfPitchAndFamily = win.VARIABLE_PITCH | win.FF_SWISS
		family := "Segoe UI"
		if icon {
			family = "Material Icons"
		}
		copy(lf.LfFaceName[:], syscall.StringToUTF16(family))
		font = win.CreateFontIndirect(&lf)
		if font == 0 {
			_ = c.DrawText(text, r.Font(size, bold, icon), color, Wr(box), flags)
			return
		}
		r.nativeFonts[key] = font
	}
	hdc := c.HDC()
	saved := win.SaveDC(hdc)
	if saved == 0 {
		return
	}
	defer win.RestoreDC(hdc, saved)
	win.SelectObject(hdc, win.HGDIOBJ(font))
	win.SetBkMode(hdc, win.TRANSPARENT)
	win.SetTextColor(hdc, win.COLORREF(color))
	b := walk.RectangleFrom96DPI(Wr(box), dpi)
	rect := win.RECT{Left: int32(b.X), Top: int32(b.Y), Right: int32(b.X + b.Width), Bottom: int32(b.Y + b.Height)}
	win.DrawTextEx(hdc, syscall.StringToUTF16Ptr(text), -1, &rect, uint32(flags)|win.DT_EDITCONTROL, nil)
}
