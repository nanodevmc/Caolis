//go:build windows

package app

import (
	"fmt"
	"time"

	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/windowframe"
)

func (d *desktop) installCustomTitleBar() error {
	mw := d.main.window
	layout, ok := mw.Layout().(*fillLayout)
	if !ok {
		return fmt.Errorf("custom caption requires the fill layout")
	}
	pressed := -1
	var lastClick time.Time
	var lastPoint win.POINT
	var bar *walk.CustomWidget
	var err error
	width := func() int {
		return bar.ClientBoundsPixels().Width * 96 / max(96, bar.DPI())
	}
	hit := func(x int) int {
		return windowframe.Button(width(), x*96/max(96, bar.DPI()))
	}
	bar, err = walk.NewCustomWidget(mw, 0, func(c *walk.Canvas, _ walk.Rectangle) error {
		if d.r == nil || d.m == nil || bar == nil {
			return nil
		}
		p := windowframe.Colors(d.m.settings.SnapshotPreferences().Theme)
		w := width()
		d.r.fill(c, rect{0, 0, w + 2, windowframe.Height}, colorscheme.Hex(p.Background), 0)
		if d.r.logo != nil {
			_ = c.DrawImageStretched(d.r.logo, wr(rect{12, 7, 20, 20}))
		}
		_ = c.DrawText("Caolis", d.r.font(14, false, false), colorscheme.Hex(p.Foreground), wr(rect{40, 0, 110, windowframe.Height}), walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
		maxIcon := "crop_square"
		if win.IsZoomed(mw.Handle()) {
			maxIcon = "filter_none"
		}
		for i, name := range []string{"remove", maxIcon, "close"} {
			b := rect{w - (3-i)*windowframe.ButtonWidth, 0, windowframe.ButtonWidth, windowframe.Height}
			if pressed == i {
				color := p.Border
				if i == 2 {
					color = 0xb3261e
				}
				d.r.fill(c, b, colorscheme.Hex(color), 0)
			}
			if glyph, ok := d.r.icons[name]; ok {
				_ = c.DrawText(string(glyph), d.r.font(18, false, true), colorscheme.Hex(p.Foreground), wr(b), walk.TextVCenter|walk.TextCenter|walk.TextSingleLine)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	bar.SetPaintMode(walk.PaintBuffered)
	bar.SetInvalidatesOnResize(true)
	if err = bar.SetMinMaxSize(walk.Size{Height: windowframe.Height}, walk.Size{Height: windowframe.Height}); err != nil {
		bar.Dispose()
		return err
	}
	toggleMax := func() {
		if win.IsZoomed(mw.Handle()) {
			win.ShowWindow(mw.Handle(), win.SW_RESTORE)
		} else {
			win.ShowWindow(mw.Handle(), win.SW_MAXIMIZE)
		}
		_ = bar.Invalidate()
	}
	bar.MouseDown().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton {
			return
		}
		if target := hit(x); target >= 0 {
			pressed = target
			win.SetCapture(bar.Handle())
			_ = bar.Invalidate()
			return
		}
		var point win.POINT
		if !win.GetCursorPos(&point) {
			return
		}
		now := time.Now()
		if !lastClick.IsZero() && now.Sub(lastClick) < 400*time.Millisecond &&
			abs32(point.X-lastPoint.X) < 5 && abs32(point.Y-lastPoint.Y) < 5 {
			lastClick = time.Time{}
			toggleMax()
			return
		}
		lastClick, lastPoint = now, point
		packed := uintptr(uint32(uint16(point.X)) | uint32(uint16(point.Y))<<16)
		win.ReleaseCapture()
		win.SendMessage(mw.Handle(), win.WM_NCLBUTTONDOWN, win.HTCAPTION, packed)
		var after win.POINT
		if win.GetCursorPos(&after) && (abs32(after.X-point.X) >= 5 || abs32(after.Y-point.Y) >= 5) {
			lastClick = time.Time{}
		}
	})
	bar.MouseUp().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton || pressed < 0 {
			return
		}
		target := pressed
		pressed = -1
		win.ReleaseCapture()
		_ = bar.Invalidate()
		if hit(x) != target || y < 0 || y*96/max(96, bar.DPI()) >= windowframe.Height {
			return
		}
		switch target {
		case 0:
			win.ShowWindow(mw.Handle(), win.SW_MINIMIZE)
		case 1:
			toggleMax()
		case 2:
			win.PostMessage(mw.Handle(), win.WM_CLOSE, 0, 0)
		}
	})
	if !windowframe.InstallWorkAreaHandler(mw.Handle()) {
		bar.Dispose()
		return fmt.Errorf("install maximize handler")
	}
	if !windowframe.RemoveCaption(mw.Handle()) {
		windowframe.RemoveWorkAreaHandler(mw.Handle())
		style := uint32(win.GetWindowLong(mw.Handle(), win.GWL_STYLE))
		win.SetWindowLong(mw.Handle(), win.GWL_STYLE, int32(style|win.WS_CAPTION))
		win.SetWindowPos(mw.Handle(), 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_FRAMECHANGED)
		bar.Dispose()
		return fmt.Errorf("could not update window frame")
	}
	d.caption = bar
	layout.caption = bar.Handle()
	mw.RequestLayout()
	return nil
}

func abs32(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}
