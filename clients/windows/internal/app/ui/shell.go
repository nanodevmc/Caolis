package ui

import (
	"fmt"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

// BuildScene composes the window from a fixed navigation rail, a scrolling
// workspace and a persistent transport. All coordinates are 96-DPI units.
func BuildScene(v View, w, h int) Scene {
	s := Scene{Width: w, Height: h, Volume: v.Volume}
	if w < 100 || h < 100 {
		return s
	}
	s.panel(Rect{0, 0, w, h}, "bg", 0)
	if v.Page == "mini" {
		miniTransport(&s, v, w, h)
		return s
	}
	if v.Page == "intro" {
		introWorkspace(&s, v, w, h)
		return s
	}
	if v.Page == "qr" {
		qrWorkspace(&s, v, w, h)
		return s
	}
	if v.Page == "lyrics" {
		return lyricWorkspace(v, w, h)
	}
	if v.Page == "full" {
		fullWorkspace(&s, v, w, h)
		return s
	}

	rail := 208
	if w < 960 || v.narrowPane {
		rail = 64
	}
	transport := 0
	if v.HasCurrent {
		transport = 88
	}
	workspaceBottom := h - transport
	shellRail(&s, v, rail, workspaceBottom)
	shellToolbar(&s, v, rail, w)
	if v.HasCurrent {
		persistentTransport(&s, v, w, h, transport)
	}
	area := Rect{rail + 28, 76, max(1, w-rail-56), max(1, workspaceBottom-88)}
	start := len(s.Items)
	end := workspacePage(&s, v, area)
	s.MaxScroll = max(0, end+12-(area.Y+area.H))
	finishScrollingPage(&s, start, area, min(max(0, v.Scroll), s.MaxScroll))
	return s
}

func tr(v View, key string) string { return localize.Translate(key, v.Lang) }

func shellRail(s *Scene, v View, width, height int) {
	s.panel(Rect{0, 0, width, height}, "surface", 0)
	s.panel(Rect{width - 1, 0, 1, height}, "surface3", 0)
	s.add(Element{Kind: "logo", Box: Rect{16, 16, 36, 36}})
	if width > 64 && height >= 400 {
		s.label(Rect{64, 13, width - 76, 25}, "Caolis", "text", 20, true, false)
		s.label(Rect{64, 38, width - 76, 18}, tr(v, "personal"), "muted", 12, false, false)
		s.label(Rect{20, 78, width - 32, 20}, tr(v, "collection"), "muted", 12, true, false)
	}
	keys := []string{"home", "search", "wave", "liked", "library"}
	icons := []string{"home", "search", "graphic_eq", "favorite_border", "library_music"}
	top := 104
	step := min(44, max(32, (height-200)/len(keys)))
	if height < 400 {
		top, step = 60, min(34, max(22, (height-132)/len(keys)))
	}
	for i, key := range keys {
		r := Rect{8, top + i*step, width - 16, min(40, step-2)}
		if v.Page == key {
			s.panel(r, "selected", 10)
			s.panel(Rect{r.X, r.Y + 9, 3, max(1, r.H-18)}, "accent", 2)
		}
		fg := "muted"
		if v.Page == key {
			fg = "accent"
		}
		s.add(Element{Kind: "icon", Box: Rect{r.X + 10, r.Y + (r.H-22)/2, 22, 22}, Text: icons[i], color: fg, size: 21})
		if width > 64 {
			s.label(Rect{r.X + 42, r.Y, r.W - 50, r.H}, tr(v, key), fg, 15, v.Page == key, false)
		}
		s.add(Element{Kind: "target", Box: r, Action: "page:" + key})
	}
	for i, a := range []struct{ key, icon, action string }{{"settings", "settings", "settings"}, {"folder", "create_new_folder", "folder"}} {
		r := Rect{8, height - 90 + i*40, width - 16, 36}
		if height < 400 {
			r.Y, r.H = height-64+i*30, 28
		}
		if r.Y < top+len(keys)*step {
			continue
		}
		s.add(Element{Kind: "icon", Box: Rect{r.X + 10, r.Y + 7, 22, 22}, Text: a.icon, color: "muted", size: 20})
		if width > 64 {
			s.label(Rect{r.X + 42, r.Y, r.W - 48, r.H}, tr(v, a.key), "text", 14, false, false)
		}
		s.add(Element{Kind: "target", Box: r, Action: a.action})
	}
}

func shellToolbar(s *Scene, v View, rail, w int) {
	s.panel(Rect{rail, 0, w - rail, 64}, "bg", 0)
	s.panel(Rect{rail, 63, w - rail, 1}, "surface3", 0)
	search := Rect{rail + 20, 12, min(440, max(100, w-rail-250)), 40}
	s.panel(search, "surface2", 12)
	s.add(Element{Kind: "icon", Box: Rect{search.X + 12, 21, 22, 22}, Text: "search", color: "muted", size: 20})
	s.Search = Rect{search.X + 42, 19, max(1, search.W-52), 26}
	s.add(Element{Kind: "target", Box: search, Action: "focus-search"})
	if w-132-(search.X+search.W) > 90 {
		s.add(Element{Kind: "ambient", Box: Rect{search.X + search.W + 16, 24, 64, 16}, color: "accent"})
	}
	for i, a := range []struct{ icon, action string }{{"picture_in_picture_alt", "mini"}, {"settings", "settings"}, {"account_circle", "profile"}} {
		s.button(Rect{w - 132 + i*40, 14, 36, 36}, "", a.icon, a.action, false)
	}
}

func introWorkspace(s *Scene, v View, w, h int) {
	width := min(520, w-48)
	r := Rect{(w - width) / 2, max(12, (h-270)/2), width, min(270, h-24)}
	s.panel(r, "surface", 18)
	s.add(Element{Kind: "logo", Box: Rect{r.X + 24, r.Y + 20, 36, 36}})
	n := min(3, max(1, v.Intro))
	s.label(Rect{r.X + 72, r.Y + 20, r.W - 96, 36}, fmt.Sprintf("Caolis   /   %02d · 03", n), "accent", 14, true, false)
	s.add(Element{Kind: "text", Box: Rect{r.X + 24, r.Y + 70, r.W - 48, 48}, Text: tr(v, fmt.Sprintf("intro%d", n)), color: "text", size: 24, bold: true, wrap: true})
	s.add(Element{Kind: "text", Box: Rect{r.X + 24, r.Y + 120, r.W - 48, 58}, Text: tr(v, fmt.Sprintf("introSub%d", n)), color: "muted", size: 16, wrap: true})
	y := r.Y + r.H - 50
	s.button(Rect{r.X + 24, y, 100, 34}, tr(v, "skip"), "", "intro-skip", false)
	key := "next"
	if n == 3 {
		key = "finish"
	}
	s.button(Rect{r.X + r.W - 140, y, 116, 34}, tr(v, key), "", "intro-next", true)
}

func qrWorkspace(s *Scene, v View, w, h int) {
	s.flatButton(Rect{16, 12, 40, 40}, "arrow_back", "back", false)
	s.label(Rect{68, 12, w - 88, 40}, tr(v, "profile"), "text", 20, true, false)
	size := min(360, min(h-96, w/2-40))
	x, y := max(16, (w/2-size)/2), max(64, (h+52-size)/2)
	s.add(Element{Kind: "qr", Box: Rect{x, y, size, size}, Text: tr(v, "qrRenderFailed")})
	rx, rw := w/2+8, w-w/2-32
	ry := max(64, (h-280)/2)
	s.label(Rect{rx, ry, rw, 28}, tr(v, "code"), "muted", 14, false, false)
	s.label(Rect{rx, ry + 28, rw, 34}, v.Qr, "accent", 21, true, false)
	help := "qrHelp"
	if !v.QRLegacy && v.QRParts > 1 {
		help = "qrPartsHelp"
	}
	s.add(Element{Kind: "text", Box: Rect{rx, ry + 68, rw, 54}, Text: tr(v, help), color: "muted", size: 14, wrap: true})
	if !v.QRLegacy && v.QRParts > 1 {
		s.label(Rect{rx, ry + 124, rw, 26}, fmt.Sprintf("%d / %d", v.QRPart, v.QRParts), "text", 15, true, false)
		if v.QRPart > 1 {
			s.button(Rect{rx, ry + 152, 36, 32}, "", "chevron_left", "qr-prev", false)
		}
		if v.QRPart < v.QRParts {
			s.button(Rect{rx + 44, ry + 152, 36, 32}, "", "chevron_right", "qr-next", false)
		}
	}
	s.button(Rect{rx, ry + 192, min(190, rw), 32}, tr(v, "saveQRImage"), "download", "save-qr", true)
	s.button(Rect{rx, ry + 230, min(190, rw), 32}, tr(v, "copyQR"), "content_copy", "copy-qr", false)
	if v.QRCanLegacy {
		key := "qrLegacy"
		if v.QRLegacy {
			key = "qrCompact"
		}
		s.button(Rect{rx, ry + 268, min(190, rw), 32}, tr(v, key), "qr_code", "qr-legacy", false)
	}
	if v.Notice != "" {
		s.label(Rect{16, h - 28, w - 32, 22}, v.Notice, "muted", 13, false, true)
	}
}

func lyricWorkspace(v View, w, h int) Scene {
	base := v
	base.Page = v.OverlayPage
	if base.Page == "" || base.Page == "lyrics" {
		base.Page = "home"
	}
	base.Scroll, base.lyricsOpen = v.OverlayScroll, true
	drawer := LyricsDrawerBounds(w, h)
	base.narrowPane = drawer.X < 760
	s := BuildScene(base, drawer.X, h)
	clipSceneToWidth(&s, drawer.X)
	s.Width = w
	s.BaseMaxScroll, s.BasePixelScroll, s.BaseScrollArea = s.MaxScroll, s.PixelScroll, s.ScrollArea
	s.drawerStart, s.DrawerBounds = len(s.Items), drawer
	s.MaxScroll, s.PixelScroll = 0, false
	r := drawer
	s.panel(r, "surface", 0)
	s.panel(Rect{r.X, 0, 1, h}, "surface3", 0)
	s.add(Element{Kind: "target", Box: r, Action: "lyrics-panel"})
	s.label(Rect{r.X + 20, 12, r.W - 72, 36}, tr(v, "lyrics"), "text", 21, true, false)
	s.flatButton(Rect{r.X + r.W - 48, 12, 36, 36}, "close", "back", false)
	s.label(Rect{r.X + 20, 52, r.W - 40, 26}, v.LyricTitle, "text", 16, true, false)
	s.label(Rect{r.X + 20, 78, r.W - 40, 22}, v.LyricArtist, "muted", 14, false, false)
	s.panel(Rect{r.X + 20, 106, r.W - 40, 1}, "surface3", 0)
	s.ScrollArea = Rect{r.X + 20, 114, r.W - 40, max(1, h-174)}
	rows, starts := v.WrappedLyrics, v.LyricStarts
	if !v.LyricsWrapped {
		rows, starts = wrapLyrics(v.LyricLines, r.W-40, 16)
	}
	s.LyricRows = starts
	visible := max(1, s.ScrollArea.H/34)
	s.MaxScroll = max(0, len(rows)-visible)
	first := min(max(0, v.Scroll), s.MaxScroll)
	if v.LyricLoading || len(v.LyricLines) == 0 {
		key := "noLyrics"
		if v.LyricLoading {
			key = "loading"
		}
		s.label(Rect{r.X + 20, 120, r.W - 40, 32}, tr(v, key), "muted", 15, false, false)
	} else {
		active := activeLyricIndex(v.LyricLines, v.Position)
		for i := first; i < min(len(rows), first+visible); i++ {
			row := rows[i]
			e := Element{Kind: "text", Box: Rect{r.X + 20, 116 + (i-first)*34, r.W - 40, 32}, Text: row.text, color: "muted", size: 16}
			if v.LyricLines[row.source].At >= 0 {
				if v.LyricFollows {
					e = timedLyricElement(e, i, rows, starts, v.LyricLines, v.Duration)
					activeRow := 0
					if active >= 0 && active < len(starts) {
						activeRow = starts[active]
					}
					if row.source != active {
						e.fade = lyricDistanceFade(max(i-activeRow, activeRow-i), visible)
					}
					e.color, e.fadeBg = "text", "surface"
				}
				e.Action = fmt.Sprintf("lyric-seek:%d", row.source)
			}
			s.add(e)
		}
	}
	s.panel(Rect{r.X + 20, h - 52, r.W - 40, 1}, "surface3", 0)
	s.label(Rect{r.X + 20, h - 46, max(1, r.W-180), 34}, v.LyricSource, "muted", 12, false, false)
	s.button(Rect{r.X + r.W - 146, h - 46, 126, 32}, tr(v, "editShort"), "edit", "edit-lyrics", false)
	return s
}
