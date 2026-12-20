//go:build windows

package desktop

import (
	ui "github.com/nanodevmc/caolis/windows/internal/app/ui"
)

import (
	"syscall"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/windowframe"
)

// The dialog uses the same palette and typography as the main window. The
// fields remain native edit controls, preserving selection, IME and clipboard.
type promptDialog struct {
	dialog              *walk.Dialog
	canvas              *walk.CustomWidget
	edits               []*walk.LineEdit
	r                   *ui.Renderer
	p                   ui.Palette
	brush               win.HBRUSH
	title, lang, submit string
	labels              []string
	values              []string
	focus               int
	hover, pressed      string
	customCaption       bool
}

const promptWidth = 464

func promptHeight(fields int) int { return 140 + 72*fields }
func promptField(i int) ui.Rect   { return ui.Rect{X: 24, Y: 80 + 72*i, W: promptWidth - 48, H: 40} }
func promptButton(fields int, save bool) ui.Rect {
	x := promptWidth - 24 - 112
	if !save {
		x -= 120
	}
	return ui.Rect{X: x, Y: promptHeight(fields) - 56, W: 112, H: 40}
}

// Window subclass callbacks run on the UI thread.
var promptWindows = map[win.HWND]*promptDialog{}
var removePromptSubclass = commonControls.NewProc("RemoveWindowSubclass")
var promptWindowProc = syscall.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
	p := promptWindows[win.HWND(hwnd)]
	if p != nil {
		isCanvas := p.canvas != nil && win.HWND(hwnd) == p.canvas.Handle()
		switch uint32(msg) {
		case win.WM_GETDLGCODE:
			// Keep Tab, Enter and Escape on this control so the dialog can
			// move focus through the painted buttons and native fields.
			code, _, _ := defaultSubclass.Call(hwnd, msg, wp, lp)
			return code | win.DLGC_WANTALLKEYS
		case win.WM_CTLCOLOREDIT:
			if isCanvas && p.brush != 0 {
				win.SetTextColor(win.HDC(wp), win.COLORREF(p.p["text"]))
				win.SetBkColor(win.HDC(wp), win.COLORREF(p.p["surface2"]))
				return uintptr(p.brush)
			}
		case win.WM_SETFOCUS:
			if !isCanvas {
				for i, edit := range p.edits {
					if edit.Handle() == win.HWND(hwnd) {
						p.focus = i
						break
					}
				}
			}
			_ = p.canvas.Invalidate()
		case win.WM_KILLFOCUS:
			_ = p.canvas.Invalidate()
		case win.WM_KEYDOWN:
			switch walk.Key(wp) {
			case walk.KeyTab:
				step := 1
				if walk.ModifiersDown()&walk.ModShift != 0 {
					step = -1
				}
				p.setFocus((p.focus + step + len(p.edits) + 2) % (len(p.edits) + 2))
				return 0
			case walk.KeyEscape:
				p.dialog.Cancel()
				return 0
			case walk.KeyReturn:
				if isCanvas && p.focus == len(p.edits) {
					p.dialog.Cancel()
				} else {
					p.accept()
				}
				return 0
			case walk.KeySpace:
				if isCanvas && p.focus >= len(p.edits) {
					if p.focus == len(p.edits) {
						p.dialog.Cancel()
					} else {
						p.accept()
					}
					return 0
				}
			}
		case win.WM_CHAR:
			// Suppress the character generated for the handled dialog keys.
			if wp == 9 || wp == 13 || wp == 27 {
				return 0
			}
		}
	}
	r, _, _ := defaultSubclass.Call(hwnd, msg, wp, lp)
	return r
})

func (p *promptDialog) subclass(hwnd win.HWND) bool {
	n, _, _ := setSubclass.Call(uintptr(hwnd), promptWindowProc, 1, 0)
	if n == 0 {
		return false
	}
	promptWindows[hwnd] = p
	return true
}

func (p *promptDialog) setFocus(index int) {
	p.focus = index
	if index < len(p.edits) {
		_ = p.edits[index].SetFocus()
	} else {
		_ = p.canvas.SetFocus()
	}
	_ = p.canvas.Invalidate()
}

func (p *promptDialog) accept() {
	// The dialog closes its child HWNDs immediately.
	p.values = make([]string, len(p.edits))
	for i, edit := range p.edits {
		p.values[i] = edit.Text()
	}
	p.dialog.Accept()
}

func (p *promptDialog) buttonAt(x, y int) string {
	if p.customCaption && (ui.Rect{X: promptWidth - 52, Y: 16, W: 32, H: 32}).Has(x, y) {
		return "close"
	}
	if promptButton(len(p.edits), true).Has(x, y) {
		return "save"
	}
	if promptButton(len(p.edits), false).Has(x, y) {
		return "cancel"
	}
	return ""
}

func (p *promptDialog) paint(c *walk.Canvas) {
	r, colors := p.r, p.p
	height := promptHeight(len(p.labels))
	r.Fill(c, ui.Rect{X: 0, Y: 0, W: promptWidth, H: height}, colors["surface3"], 0)
	r.Fill(c, ui.Rect{X: 1, Y: 1, W: promptWidth - 2, H: height - 2}, colors["surface"], 0)
	draw := func(text string, box ui.Rect, color string, size int, bold, center bool) {
		flags := walk.TextVCenter | walk.TextSingleLine | walk.TextNoPrefix | walk.TextEndEllipsis
		if center {
			flags |= walk.TextCenter
		}
		_ = c.DrawText(text, r.Font(size, bold, false), colors[color], ui.Wr(box), flags)
	}
	draw(p.title, ui.Rect{X: 24, Y: 12, W: promptWidth - 88, H: 36}, "text", 22, true, false)
	if p.customCaption {
		box := ui.Rect{X: promptWidth - 52, Y: 16, W: 32, H: 32}
		if p.hover == "close" || p.pressed == "close" {
			r.Fill(c, box, colors["surface3"], 16)
		}
		if icon, ok := r.Icons["close"]; ok {
			_ = c.DrawText(string(icon), r.Font(18, false, true), colors["muted"], ui.Wr(box), walk.TextVCenter|walk.TextCenter|walk.TextSingleLine)
		} else {
			draw("×", box, "muted", 20, false, true)
		}
	}
	for i, label := range p.labels {
		draw(label, ui.Rect{X: 24, Y: 52 + i*72, W: promptWidth - 48, H: 24}, "muted", 14, false, false)
		field := promptField(i)
		border := colors["surface3"]
		if p.focus == i {
			border = colors["accent"]
		}
		r.Fill(c, field, border, 10)
		r.Fill(c, field.Inset(1), colors["surface2"], 9)
	}
	r.Fill(c, ui.Rect{X: 24, Y: promptHeight(len(p.labels)) - 72, W: promptWidth - 48, H: 1}, colors["surface3"], 0)
	for _, save := range []bool{false, true} {
		action, color, fg, index := "cancel", "surface2", "text", len(p.edits)
		if save {
			action, color, fg, index = "save", "accent", "onAccent", len(p.edits)+1
		}
		box := promptButton(len(p.edits), save)
		if p.focus == index {
			r.Fill(c, box, colors["accent"], 20)
			box = box.Inset(2)
		}
		bg := colors[color]
		if p.hover == action || p.pressed == action {
			bg = colorscheme.Mix(bg, colors["text"], 0.12)
		}
		r.Fill(c, box, bg, 20)
		label := localize.Translate(action, p.lang)
		if save {
			label = p.submit
		}
		draw(label, box, fg, 15, false, true)
	}
}

func (p *promptDialog) dispose() {
	for hwnd, owner := range promptWindows {
		if owner == p {
			delete(promptWindows, hwnd)
			removePromptSubclass.Call(uintptr(hwnd), 1)
		}
	}
	for _, edit := range p.edits {
		edit.Dispose()
	}
	p.dialog.Dispose()
	if p.brush != 0 {
		win.DeleteObject(win.HGDIOBJ(p.brush))
	}
}

func (d *desktop) prompt(lang, title, submit string, labels, defaults []string) ([]string, bool) {
	p, ok := newPromptDialog(d.main.window, d.r, d.m.Settings.SnapshotPreferences().Theme, lang, title, submit, labels, defaults)
	if !ok {
		return nil, false
	}
	defer p.dispose()
	if p.dialog.Run() != walk.DlgCmdOK {
		return nil, false
	}
	return p.values, true
}

func newPromptDialog(owner walk.Form, r *ui.Renderer, theme, lang, title, submit string, labels, defaults []string) (*promptDialog, bool) {
	dlg, err := walk.NewDialogWithFixedSize(owner)
	if err != nil {
		return nil, false
	}
	p := &promptDialog{dialog: dlg, r: r, p: colorscheme.Colors(theme), title: title, lang: lang, submit: submit, labels: labels}
	created := false
	defer func() {
		if !created {
			p.dispose()
		}
	}()
	// Walk requires a layout for the dialog's client composite when it is
	// shown. The canvas fills that area and positions its own child edits.
	layout := walk.NewVBoxLayout()
	if layout.SetMargins(walk.Margins{}) != nil || layout.SetSpacing(0) != nil || dlg.SetLayout(layout) != nil {
		return nil, false
	}
	_ = dlg.SetTitle(title)
	p.customCaption = windowframe.RemoveCaption(dlg.Handle())
	if !p.customCaption {
		windowframe.ApplyTheme(dlg.Handle(), theme)
	}
	if dlg.SetClientSize(walk.Size{Width: promptWidth, Height: promptHeight(len(labels))}) != nil {
		return nil, false
	}
	brush := win.LOGBRUSH{LbStyle: win.BS_SOLID, LbColor: win.COLORREF(p.p["surface2"])}
	p.brush = win.CreateBrushIndirect(&brush)
	p.canvas, err = walk.NewCustomWidget(dlg, win.WS_TABSTOP|win.WS_CLIPCHILDREN, func(c *walk.Canvas, _ walk.Rectangle) error {
		p.paint(c)
		return nil
	})
	if err != nil || p.brush == 0 || !p.subclass(p.canvas.Handle()) {
		return nil, false
	}
	p.canvas.SetPaintMode(walk.PaintBuffered)
	_ = p.canvas.SetBounds(walk.Rectangle{Width: promptWidth, Height: promptHeight(len(labels))})
	for i := range labels {
		ed, err := walk.NewLineEdit(dlg)
		if err != nil {
			return nil, false
		}
		p.edits = append(p.edits, ed)
		_ = dlg.Children().Remove(ed)
		style := uint32(win.GetWindowLong(ed.Handle(), win.GWL_STYLE))
		win.SetWindowLong(ed.Handle(), win.GWL_STYLE, int32((style&^(win.WS_POPUP|win.WS_BORDER))|win.WS_CHILD))
		ex := uint32(win.GetWindowLong(ed.Handle(), win.GWL_EXSTYLE))
		win.SetWindowLong(ed.Handle(), win.GWL_EXSTYLE, int32(ex&^win.WS_EX_CLIENTEDGE))
		win.SetParent(ed.Handle(), p.canvas.Handle())
		empty, _ := syscall.UTF16PtrFromString("")
		windowTheme.Call(uintptr(ed.Handle()), uintptr(unsafe.Pointer(empty)), uintptr(unsafe.Pointer(empty)))
		if !p.subclass(ed.Handle()) {
			return nil, false
		}
		ed.SetFont(r.Font(16, false, false))
		field := promptField(i)
		_ = ed.SetBounds(walk.Rectangle{X: field.X + 12, Y: field.Y + 7, Width: field.W - 24, Height: field.H - 14})
		if i < len(defaults) {
			_ = ed.SetText(defaults[i])
		}
	}
	p.canvas.MouseMove().Attach(func(x, y int, _ walk.MouseButton) {
		dpi := max(96, p.canvas.DPI())
		hover := p.buttonAt(x*96/dpi, y*96/dpi)
		if hover != p.hover {
			p.hover = hover
			_ = p.canvas.Invalidate()
		}
	})
	p.canvas.MouseDown().Attach(func(x, y int, b walk.MouseButton) {
		if b != walk.LeftButton {
			return
		}
		dpi := max(96, p.canvas.DPI())
		lx, ly := x*96/dpi, y*96/dpi
		p.pressed = p.buttonAt(lx, ly)
		if p.customCaption && p.pressed == "" && ly < 48 {
			var point win.POINT
			if win.GetCursorPos(&point) {
				packed := uintptr(uint32(uint16(point.X)) | uint32(uint16(point.Y))<<16)
				win.ReleaseCapture()
				win.SendMessage(dlg.Handle(), win.WM_NCLBUTTONDOWN, win.HTCAPTION, packed)
			}
			return
		}
		if p.pressed != "" {
			if p.pressed != "close" {
				index := len(p.edits)
				if p.pressed == "save" {
					index++
				}
				p.setFocus(index)
			}
			win.SetCapture(p.canvas.Handle())
		}
	})
	p.canvas.MouseUp().Attach(func(x, y int, b walk.MouseButton) {
		if b != walk.LeftButton || p.pressed == "" {
			return
		}
		dpi := max(96, p.canvas.DPI())
		action := p.buttonAt(x*96/dpi, y*96/dpi)
		pressed := p.pressed
		p.pressed = ""
		win.ReleaseCapture()
		if action == pressed {
			if action == "save" {
				p.accept()
			} else {
				dlg.Cancel()
			}
		}
	})
	dlg.Starting().Attach(func() {
		if len(p.edits) > 0 {
			p.setFocus(0)
		} else {
			p.setFocus(1)
		}
	})
	created = true
	return p, true
}
