package ui

import (
	audiodevice "github.com/nanodevmc/caolis/windows/internal/app/audiodevice"
	slices "slices"
)

import (
	"fmt"
	"math"
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

type Rect struct{ X, Y, W, H int }

func (r Rect) Has(x, y int) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}
func (r Rect) Inset(n int) Rect { return Rect{r.X + n, r.Y + n, max(0, r.W-2*n), max(0, r.H-2*n)} }
func (r Rect) Intersect(b Rect) Rect {
	x, y := max(r.X, b.X), max(r.Y, b.Y)
	return Rect{x, y, max(0, min(r.X+r.W, b.X+b.W)-x), max(0, min(r.Y+r.H, b.Y+b.H)-y)}
}

type Element struct {
	Kind, Text, color, background, Action string
	Box, clip                             Rect
	size, radius                          int
	bold, center, hasIcon, wrap           bool
	lyricStart, lyricEnd                  float64
	lyricOffset, lyricChars, lyricTotal   int
	fade                                  float64
	fadeBg                                string
}
type Scene struct {
	Items                    []Element
	Width, Height, MaxScroll int
	Search, ScrollArea       Rect
	PixelScroll              bool
	LyricRows                []int
	Volume                   float64
	drawerStart              int
	DrawerBounds             Rect
	BaseMaxScroll            int
	BasePixelScroll          bool
	BaseScrollArea           Rect
	playerBounds             Rect
	playerStart, playerEnd   int
}

func (s *Scene) add(e Element) {
	if e.Box.W > 0 && e.Box.H > 0 {
		s.Items = append(s.Items, e)
	}
}
func (s *Scene) panel(r Rect, color string, radius int) {
	s.add(Element{Kind: "panel", Box: r, background: color, radius: radius})
}
func (s *Scene) label(r Rect, text, color string, size int, bold, center bool) {
	s.add(Element{Kind: "text", Box: r, Text: text, color: color, size: size, bold: bold, center: center})
}

func addLanguageStats(s *Scene, box Rect, labels []string, empty string, font int) int {
	if len(labels) == 0 {
		s.label(box, empty, "muted", font, false, false)
		return box.H
	}
	columns := 1
	if box.W >= 350 {
		columns = 2
	}
	width := box.W / columns
	for i, label := range labels {
		s.label(Rect{box.X + (i%columns)*width, box.Y + (i/columns)*box.H, width - 8, box.H}, label, "muted", font, false, false)
	}
	return ((len(labels) + columns - 1) / columns) * box.H
}
func (s *Scene) button(r Rect, text, icon, action string, active bool) {
	bg, fg := "surface2", "text"
	if active {
		bg, fg = "accent", "onAccent"
	}
	s.add(Element{Kind: "button", Box: r, Text: text, color: fg, background: bg, Action: action, radius: min(r.W, r.H) / 2, size: 14, hasIcon: icon != ""})
	if icon != "" {
		x := r.X + 10
		if text == "" {
			x = r.X + (r.W-24)/2
		}
		s.add(Element{Kind: "icon", Box: Rect{x, r.Y + (r.H-24)/2, 24, 24}, Text: icon, color: fg, size: 22})
	}
}
func (s *Scene) flatButton(r Rect, icon, action string, active bool) {
	color := "muted"
	if active {
		color = "accent"
	}
	s.add(Element{Kind: "icon", Box: r, Text: icon, color: color, size: 23})
	s.add(Element{Kind: "target", Box: r, Action: action})
}
func (s Scene) Hit(x, y int) (string, Rect) {
	for i := len(s.Items) - 1; i >= 0; i-- {
		e := s.Items[i]
		if e.Action != "" && e.Box.Has(x, y) && (e.clip == (Rect{}) || e.clip.Has(x, y)) {
			return e.Action, e.Box
		}
	}
	return "", Rect{}
}

func (s Scene) Focusable(index int) bool {
	e := s.Items[index]
	if e.Action == "" || e.Action == "lyrics-panel" {
		return false
	}
	if e.clip != (Rect{}) && !e.clip.Has(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2) {
		return false
	}
	if s.DrawerBounds != (Rect{}) && index < s.drawerStart {
		b := e.Box
		if e.clip != (Rect{}) {
			b = b.Intersect(e.clip)
		}
		if s.DrawerBounds.Has(b.X+b.W/2, b.Y+b.H/2) {
			return false
		}
	}
	return true
}

type View struct {
	Page, Lang, Theme, Query, Notice, Artist, Profile       string
	ArtistSummary, ArtistURL                                string
	ArtistRating                                            int
	OutputStatus                                            string
	Tracks                                                  []domain.Track
	Current                                                 domain.Track
	HasCurrent, Playing, Loading, Searching, Scanning, Wave bool
	Ranking                                                 bool
	ArtistLoading                                           bool
	Position, Duration, Volume                              float64
	Levels                                                  [64]float64
	Scroll                                                  int
	LyricLines                                              []lyrictext.Line
	WrappedLyrics                                           []lyricDisplayLine
	LyricStarts                                             []int
	LyricsWrapped                                           bool
	LyricLoading                                            bool
	Intro                                                   int
	Qr                                                      string
	Tray, Recommend, Autoplay, Shuffle, Repeat              bool
	Outputs                                                 []audiodevice.Device
	SelectedOutput                                          string
	OverlayPage, LyricTitle, LyricArtist, LyricSource       string
	OverlayScroll                                           int
	LyricFollows                                            bool
	lyricsOpen, narrowPane                                  bool
	Animations                                              string
	QuickActions                                            []string
	ProfileLanguages                                        []string
	ProfileArtists, ProfileGenres                           []string
	ProfilePlays, ProfileTracks                             int
	InfoLines                                               []string
	AppVersion, UpdateStatus                                string
	UpdateAvailable, UpdateInstallable, UpdateBusy          bool
}

func NextAnimationMode(mode string) string {
	switch mode {
	case "on":
		return "off"
	case "off":
		return "system"
	default:
		return "on"
	}
}
func clockText(t float64) string {
	if t < 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		t = 0
	}
	return fmt.Sprintf("%d:%02d", int(t)/60, int(t)%60)
}

// Windows may deliver several wheel notches in one message.
func WheelScrollStep(delta int, pixels bool) int {
	notches := max(1, max(delta, -delta)/120)
	if pixels {
		return 72 * notches
	}
	return 3 * notches
}

func likeIcon(liked bool) string {
	if liked {
		return "favorite"
	}
	return "favorite_border"
}

func DislikeIcon(disliked bool) string {
	if disliked {
		return "thumb_down"
	}
	return "thumb_down_off_alt"
}

func BuildScene(v View, w, h int) Scene {
	s := Scene{Width: w, Height: h, Volume: v.Volume}
	if w < 100 || h < 100 {
		return s
	}
	t := func(k string) string { return localize.Translate(k, v.Lang) }
	s.panel(Rect{0, 0, w, h}, "bg", 0)
	if v.Page == "mini" {
		s.panel(Rect{0, 0, w, h}, "surface", 18)
		if v.HasCurrent {
			s.add(Element{Kind: "art", Box: Rect{18, 20, 64, 64}, Text: v.Current.ID, background: "surface2", radius: 12})
			s.label(Rect{94, 20, w - 140, 30}, domain.TrackSearchTitle(v.Current.Title), "text", 17, true, false)
			artist := v.Current.Artist
			if v.Loading {
				artist = t("loading")
			}
			s.label(Rect{94, 50, w - 140, 28}, artist, "muted", 13, false, false)
		}
		s.flatButton(Rect{w - 43, 16, 28, 32}, "close", "close-mini", false)
		type control struct{ icon, action string }
		controls := []control{{"skip_previous", "previous"}, {playIcon(v.Playing, v.Loading), "toggle"}, {"skip_next", "next"}}
		quick := map[string]control{
			"like": {likeIcon(v.Current.Liked), "like-current"}, "queue": {"queue_music", "queue"},
			"open-app": {"open_in_full", "full"}, "settings": {"settings", "settings"},
			"shuffle": {"shuffle", "shuffle"},
		}
		for _, key := range v.QuickActions {
			if c, ok := quick[key]; ok {
				controls = append(controls, c)
			}
		}
		cell := max(1, (w-28)/len(controls))
		size := min(36, cell-3)
		start := (w - cell*len(controls)) / 2
		for i, c := range controls {
			r := Rect{start + i*cell + (cell-size)/2, 99, size, size}
			s.button(r, "", c.icon, c.action, c.action == "toggle" || c.action == "like-current" && v.Current.Liked)
		}
		addSeek(&s, v, Rect{20, 150, w - 40, 18})
		return s
	}
	if v.Page == "intro" {
		r := Rect{(w - min(w-60, 580)) / 2, (h - 300) / 2, min(w-60, 580), 300}
		s.panel(r, "surface", 24)
		i := min(3, max(1, v.Intro))
		s.label(Rect{r.X + 30, r.Y + 22, r.W - 60, 30}, fmt.Sprintf("CAOLIS  ·  0%d / 03", i), "accent", 13, true, false)
		s.label(Rect{r.X + 30, r.Y + 65, r.W - 60, 48}, t(fmt.Sprintf("intro%d", i)), "text", 25, true, false)
		s.label(Rect{r.X + 30, r.Y + 118, r.W - 60, 50}, t(fmt.Sprintf("introSub%d", i)), "muted", 16, false, false)
		s.button(Rect{r.X + 30, r.Y + 230, 110, 40}, t("skip"), "", "intro-skip", false)
		s.button(Rect{r.X + r.W - 155, r.Y + 230, 125, 40}, t(map[bool]string{true: "finish", false: "next"}[i == 3]), "", "intro-next", true)
		return s
	}
	if v.Page == "lyrics" {
		base := v
		base.Page = v.OverlayPage
		if base.Page == "" || base.Page == "lyrics" {
			base.Page = "home"
		}
		base.Scroll = v.OverlayScroll
		base.lyricsOpen = true
		drawer := LyricsDrawerBounds(w, h)
		base.narrowPane = drawer.X < 760
		s = BuildScene(base, drawer.X, h)
		// Keep the window coordinates while the base content occupies its own pane.
		clipSceneToWidth(&s, drawer.X)
		s.Width = w
		s.BaseMaxScroll, s.BasePixelScroll, s.BaseScrollArea = s.MaxScroll, s.PixelScroll, s.ScrollArea
		s.drawerStart = len(s.Items)
		s.DrawerBounds = drawer
		s.MaxScroll = 0
		s.PixelScroll = false
		r := drawer
		s.ScrollArea = Rect{r.X + 20, 120, r.W - 40, max(1, h-194)}
		s.panel(r, "surface", 0)
		s.panel(Rect{r.X, 0, 1, h}, "surface3", 0)
		// Capture clicks on the panel before adding its controls.
		s.add(Element{Kind: "target", Box: r, Action: "lyrics-panel"})
		s.label(Rect{r.X + 20, 16, r.W - 76, 36}, t("lyrics"), "text", 23, true, false)
		s.flatButton(Rect{r.X + r.W - 48, 16, 32, 36}, "close", "back", false)
		s.add(Element{Kind: "text", Box: Rect{r.X + 20, 54, r.W - 40, 30}, Text: v.LyricTitle, color: "text", size: 17, bold: true})
		s.label(Rect{r.X + 20, 84, r.W - 40, 24}, v.LyricArtist, "muted", 14, false, false)
		s.panel(Rect{r.X + 20, 112, r.W - 40, 1}, "surface3", 0)
		rows, starts := v.WrappedLyrics, v.LyricStarts
		if !v.LyricsWrapped {
			rows, starts = wrapLyrics(v.LyricLines, r.W-40, 16)
		}
		s.LyricRows = starts
		visible := max(1, s.ScrollArea.H/34)
		s.MaxScroll = max(0, len(rows)-visible)
		start := min(max(0, v.Scroll), s.MaxScroll)
		if v.LyricLoading || len(v.LyricLines) == 0 {
			msg := t("noLyrics")
			if v.LyricLoading {
				msg = t("loading")
			}
			s.add(Element{Kind: "text", Box: Rect{r.X + 20, 126, r.W - 40, 48}, Text: msg, color: "muted", size: 16, wrap: true})
		} else {
			active := activeLyricIndex(v.LyricLines, v.Position)
			for i := start; i < min(len(rows), start+visible); i++ {
				line := rows[i]
				e := Element{Kind: "text", Box: Rect{r.X + 20, 122 + (i-start)*34, r.W - 40, 32}, Text: line.text, color: "muted", size: 16}
				if v.LyricLines[line.source].At >= 0 {
					if v.LyricFollows {
						e = timedLyricElement(e, i, rows, starts, v.LyricLines, v.Duration)
						activeRow := 0
						if active >= 0 && active < len(starts) {
							activeRow = starts[active]
						}
						if line.source != active {
							e.fade = lyricDistanceFade(max(i-activeRow, activeRow-i), visible)
						}
						e.color, e.fadeBg = "text", "surface"
					}
					e.Action = fmt.Sprintf("lyric-seek:%d", line.source)
				}
				s.add(e)
			}
		}
		s.panel(Rect{r.X + 20, h - 64, r.W - 40, 1}, "surface3", 0)
		buttonW, buttonText := 184, t("editQuery")
		if r.W < 340 {
			buttonW, buttonText = 126, t("editShort")
		}
		s.label(Rect{r.X + 20, h - 54, max(0, r.W-buttonW-48), 34}, v.LyricSource, "muted", 12, false, false)
		s.button(Rect{r.X + r.W - buttonW - 20, h - 54, buttonW, 36}, buttonText, "edit", "edit-lyrics", false)
		return s
	}
	if v.Page == "full" || v.Page == "qr" {
		if v.Page == "full" {
			s.add(Element{Kind: "ambient", Box: Rect{w/2 - 36, 10, 72, 8}, color: "accent"})
		}
		s.flatButton(Rect{22, 22, 44, 44}, "arrow_back", "back", false)
		title := t("now")
		if v.Page == "full" && v.Loading {
			title = t("loading")
		}
		if v.Page == "qr" || v.Page == "import" || v.Page == "profile-edit" {
			title = t("profile")
		}
		s.label(Rect{80, 22, w - 160, 44}, title, "accent", 13, false, true)
		if v.Page == "full" {
			if w < 620 {
				addCompactFullPlayer(&s, v, w, h)
				return s
			}
			s.flatButton(Rect{w - 92, 22, 38, 44}, DislikeIcon(v.Current.Disliked), "dislike-current", v.Current.Disliked)
			s.flatButton(Rect{w - 48, 22, 38, 44}, likeIcon(v.Current.Liked), "like-current", v.Current.Liked)
			gap := min(70, max(36, w/20))
			aw := min(440, min((w-120-gap)/2, h-150))
			rw := min(480, w-aw-gap-80)
			x := (w - aw - gap - rw) / 2
			y := max(78, (h+52-aw)/2)
			if v.HasCurrent {
				s.add(Element{Kind: "art", Box: Rect{x, y, aw, aw}, Text: v.Current.ID, background: "surface2", radius: 22})
			} else {
				s.panel(Rect{x, y, aw, aw}, "surface2", 22)
			}
			rx := x + aw + gap
			if h < 520 {
				fontSize := 22
				lines := titleLineCount(domain.TrackSearchTitle(v.Current.Title), rw, fontSize)
				titleH := min(lines*31+6, max(24, h-270))
				metadataH := 0
				if v.HasCurrent {
					metadataH = titleH + 26
				}
				total := 30 + metadataH + 40 + 52 + 18
				ry := max(76, (h+52-total)/2)
				s.add(Element{Kind: "wave", Box: Rect{rx, ry, rw, 24}, Text: "player", color: "accent"})
				ry += 30
				if v.HasCurrent {
					s.add(Element{Kind: "text", Box: Rect{rx, ry, rw, titleH}, Text: domain.TrackSearchTitle(v.Current.Title), color: "text", size: fontSize, bold: true, wrap: true})
					ry += titleH
					addArtistLinks(&s, v.Current, Rect{rx, ry, rw, 22}, 14)
					ry += 26
				}
				if !v.lyricsOpen {
					s.button(Rect{rx + (rw-140)/2, ry, 140, 32}, t("lyrics"), "lyrics", "lyrics", false)
					ry += 40
				}
				cx := rx + rw/2
				s.flatButton(Rect{cx - 78, ry + 2, 36, 40}, "skip_previous", "previous", false)
				s.button(Rect{cx - 22, ry, 44, 44}, "", playIcon(v.Playing, v.Loading), "toggle", true)
				s.flatButton(Rect{cx + 42, ry + 2, 36, 40}, "skip_next", "next", false)
				ry += 52
				addTimedSeek(&s, v, Rect{rx, ry, rw, 18})
				return s
			}
			fontSize := 42
			if rw < 350 {
				fontSize = 32
			}
			if h < 520 {
				fontSize = min(fontSize, 28)
			}
			lines := titleLineCount(domain.TrackSearchTitle(v.Current.Title), rw, fontSize)
			titleH := min(max(1, lines)*(fontSize*14/10)+8, max(1, h-332))
			total := 36 + 20 + titleH + 24 + 14 + 42 + 12 + 60 + 12 + 26
			ry := min(max(76, (h+52-total)/2), max(76, h-12-(56+titleH+38+54+76+20)))
			s.add(Element{Kind: "wave", Box: Rect{rx, ry, rw, 36}, Text: "player", color: "accent"})
			ry += 56
			if v.HasCurrent {
				s.add(Element{Kind: "text", Box: Rect{rx, ry + 3, rw, titleH - 3}, Text: domain.TrackSearchTitle(v.Current.Title), color: "text", size: fontSize, bold: true, wrap: true})
				ry += titleH
				addArtistLinks(&s, v.Current, Rect{rx, ry, rw, 26}, 15)
				ry += 38
			}
			if !v.lyricsOpen {
				s.button(Rect{rx + (rw-145)/2, ry, 145, 42}, t("lyrics"), "lyrics", "lyrics", false)
				ry += 54
			}
			cx := rx + rw/2
			s.flatButton(Rect{cx - 100, ry + 8, 42, 44}, "skip_previous", "previous", false)
			s.button(Rect{cx - 32, ry, 64, 64}, "", playIcon(v.Playing, v.Loading), "toggle", true)
			s.flatButton(Rect{cx + 58, ry + 8, 42, 44}, "skip_next", "next", false)
			ry += 76
			addTimedSeek(&s, v, Rect{rx, ry, rw, 20})
			return s
		}
		if v.Page == "qr" {
			s.label(Rect{40, 72, w - 80, 28}, t("code")+": "+v.Qr, "accent", 20, true, true)
			s.label(Rect{40, 101, w - 80, 22}, t("qrHelp"), "muted", 13, false, true)
			qrSize := min(480, min(w-80, h-190))
			s.add(Element{Kind: "qr", Box: Rect{(w - qrSize) / 2, 126, qrSize, qrSize}, Text: t("qrRenderFailed"), background: "surface2", radius: 12})
			buttonY := 132 + qrSize
			s.button(Rect{w/2 - 166, buttonY, 160, 36}, t("saveQRImage"), "download", "save-qr", true)
			s.button(Rect{w/2 + 6, buttonY, 160, 36}, t("copyQR"), "content_copy", "copy-qr", false)
			if v.Notice != "" {
				s.label(Rect{40, buttonY + 38, w - 80, 20}, v.Notice, "muted", 13, false, true)
			}
		}
		return s
	}
	margin := 14
	side := min(252, max(188, w/5))
	if v.narrowPane {
		side = 64
	}
	bottom := 82
	bodyBottom := h - bottom - 24
	if !v.HasCurrent {
		bodyBottom = h - 14
	}
	s.panel(Rect{margin, 14, side, bodyBottom - 20}, "surface", 24)
	logoX := margin + 16
	if v.narrowPane {
		logoX = margin + (side-42)/2
	}
	s.add(Element{Kind: "logo", Box: Rect{logoX, 31, 42, 42}, Text: "logo", background: "surface2", radius: 12})
	if !v.narrowPane {
		s.label(Rect{margin + 68, 30, side - 80, 24}, "Caolis", "text", 19, true, false)
		s.label(Rect{margin + 68, 54, side - 80, 18}, t("personal"), "muted", 10, false, false)
	}
	compact := h < 560 || v.narrowPane
	if !v.narrowPane && (!compact || bodyBottom >= 365) {
		s.label(Rect{margin + 18, 91, side - 36, 22}, t("collection"), "muted", 11, true, false)
	}
	navTop, navStep, navH := 119, 43, 38
	if compact && bodyBottom < 365 {
		navTop = 80
		navStep = max(18, min(32, (bodyBottom-160)/5))
		navH = min(30, navStep-2)
	} else if bodyBottom < 430 {
		navTop = 109
		navStep = max(24, min(43, (bodyBottom-211)/5))
		navH = min(38, navStep-2)
	}
	for i, key := range []string{"home", "search", "wave", "liked", "library"} {
		icons := []string{"home", "search", "graphic_eq", "favorite_border", "library_music"}
		r := Rect{margin + 14, navTop + i*navStep, side - 28, navH}
		if v.Page == key {
			s.panel(r, "selected", 18)
		}
		s.add(Element{Kind: "icon", Box: Rect{r.X + 10, r.Y + (r.H-22)/2, 22, 22}, Text: icons[i], color: "muted", size: 21})
		if !v.narrowPane {
			s.label(Rect{r.X + 42, r.Y, r.W - 48, r.H}, t(key), map[bool]string{true: "accent", false: "text"}[v.Page == key], 15, false, false)
		}
		s.add(Element{Kind: "target", Box: r, Action: "page:" + key})
	}
	for i, key := range []string{"settings", "folder"} {
		r := Rect{margin + 14, bodyBottom - 100 + i*40, side - 28, 36}
		if compact && bodyBottom < 365 {
			r.Y, r.H = bodyBottom-68+i*32, 30
		}
		s.add(Element{Kind: "icon", Box: Rect{r.X + 10, r.Y + (r.H-22)/2, 22, 22}, Text: []string{"settings", "create_new_folder"}[i], color: "muted", size: 20})
		if !v.narrowPane {
			s.label(Rect{r.X + 42, r.Y, r.W - 44, r.H}, t(key), "text", 14, false, false)
		}
		s.add(Element{Kind: "target", Box: r, Action: key})
	}
	x := margin + side + 12
	ww := w - x - margin
	s.panel(Rect{x, 14, ww, bodyBottom - 20}, "surface", 24)
	s.panel(Rect{x + 26, 31, min(440, ww-180), 46}, "surface2", 23)
	ambientY := 79
	if compact {
		ambientY = 18
	}
	s.add(Element{Kind: "ambient", Box: Rect{x + ww - 148, ambientY, 128, 10}, color: "accent"})
	s.add(Element{Kind: "icon", Box: Rect{x + 42, 43, 22, 22}, Text: "search", color: "muted", size: 20})
	// A single-line Windows EDIT aligns its text to the top of its bounds.
	// Center the control's text line inside the painted search pill.
	s.Search = Rect{x + 72, 41, min(374, ww-246), 26}
	s.add(Element{Kind: "target", Box: Rect{x + 26, 31, min(440, ww-180), 46}, Action: "focus-search"})
	for i, a := range []struct{ icon, action string }{{"picture_in_picture_alt", "mini"}, {"settings", "settings"}, {"account_circle", "profile"}} {
		s.button(Rect{x + ww - 148 + i*45, 33, 38, 38}, "", a.icon, a.action, false)
	}
	content := Rect{x + 32, 100, ww - 64, bodyBottom - 114}
	if compact {
		content.Y = 84
		content.H = bodyBottom - 98
	}
	if v.HasCurrent {
		addBottomPlayer(&s, v, w, h, bottom)
	}
	if content.W < 100 || content.H < 20 {
		return s
	}
	// The toolbar, navigation and player stay fixed. Everything added after
	// this point belongs to the scrolling page on track-list screens.
	pageStart := len(s.Items)
	pageTitle := map[string]string{"home": "homeTitle", "search": "searchTitle", "wave": "wave", "liked": "liked", "library": "library", "settings": "settings", "queue": "queue", "profile": "profile", "artist": "artist", "outputs": "outputs", "themes": "theme", "languages": "language", "quick-actions": "quickActions", "statistics": "statistics", "why": "why", "changelog": "changelog", "updates": "updates"}[v.Page]
	if pageTitle == "" {
		pageTitle = "homeTitle"
	}
	title := t(pageTitle)
	if v.Page == "artist" {
		title = v.Artist
	}
	titleSize := 38
	if content.W < 560 {
		titleSize = 25
	}
	headerH := 52
	if compact {
		titleSize = min(titleSize, 26)
		headerH = 34
	}
	titleBox := Rect{content.X, content.Y, content.W, headerH}
	if slices.Contains([]string{"themes", "languages", "quick-actions", "outputs", "artist", "profile", "queue", "statistics", "why", "changelog", "updates"}, v.Page) {
		s.flatButton(Rect{content.X, content.Y + (headerH-34)/2, 34, 34}, "arrow_back", "back", false)
		titleBox.X += 42
		titleBox.W -= 42
	}
	s.label(titleBox, title, "text", titleSize, true, false)
	sub := map[string]string{"home": t("homeSub"), "search": t("searchSub"), "wave": t("forYouSub")}[v.Page]
	if v.Page == "search" && v.Query != "" && len(v.Tracks) > 0 {
		sub += " · " + fmt.Sprintf(t("trackCount"), len(v.Tracks))
	}
	if v.Page == "search" && v.Searching {
		sub += " · " + t("searching")
	}
	if v.Scanning && slices.Contains([]string{"home", "library", "wave"}, v.Page) {
		if sub != "" {
			sub += " · "
		}
		sub += t("scan")
	}
	if v.Page == "queue" {
		sub = fmt.Sprintf(t("trackCount"), len(v.Tracks))
	}
	if v.Page == "wave" {
		sub = t("waveOnline")
	}
	if v.Notice != "" && slices.Contains([]string{"settings", "themes", "languages", "quick-actions", "outputs"}, v.Page) {
		sub = v.Notice
	}
	cy := content.Y + 92
	if compact {
		cy = content.Y + 38
		if sub != "" && content.H >= 220 {
			s.label(Rect{content.X, content.Y + 34, content.W, 20}, sub, "muted", 13, false, false)
			cy += 18
		}
	} else {
		s.label(Rect{content.X, content.Y + 55, content.W, 25}, sub, "muted", 15, false, false)
	}
	if v.Page == "updates" {
		s.label(Rect{content.X, cy, content.W, 24}, t("version")+" "+v.AppVersion, "text", 16, true, false)
		status := v.UpdateStatus
		if v.UpdateBusy {
			status = t("loading")
		}
		s.label(Rect{content.X, cy + 26, content.W, 24}, status, "muted", 14, false, false)
		s.button(Rect{content.X, cy + 54, 135, 34}, t("checkUpdates"), "refresh", "check-updates", false)
		if v.UpdateAvailable {
			if v.UpdateInstallable && !v.UpdateBusy {
				s.button(Rect{content.X + 143, cy + 54, 195, 34}, t("installUpdate"), "download", "install-update", true)
			} else if !v.UpdateInstallable {
				s.button(Rect{content.X + 143, cy + 54, 155, 34}, t("openRelease"), "open_in_new", "open-release", true)
			}
		}
		cy += 98
	}
	if slices.Contains([]string{"statistics", "why", "changelog", "updates"}, v.Page) {
		start := len(s.Items)
		y := cy
		for _, line := range v.InfoLines {
			rows, _ := wrapLyrics([]lyrictext.Line{{Text: line}}, content.W-28, 15)
			rowH := max(46, len(rows)*20+12)
			r := Rect{content.X, y, content.W, rowH}
			s.panel(r, "surface2", 12)
			s.add(Element{Kind: "text", Box: Rect{r.X + 14, r.Y + 5, r.W - 28, r.H - 10}, Text: line, color: "text", size: 15, wrap: true})
			y += rowH + 6
		}
		s.MaxScroll = max(0, y-(content.Y+content.H))
		finishScrollingPage(&s, start, Rect{content.X, cy, content.W, max(1, content.Y+content.H-cy)}, min(max(0, v.Scroll), s.MaxScroll))
		return s
	}
	if v.Page == "home" || v.Page == "wave" {
		if v.Page == "home" {
			if compact {
				hero := Rect{content.X, cy, content.W, 64}
				s.panel(hero, "hero", 16)
				bw := min(184, hero.W/2)
				s.label(Rect{hero.X + 12, hero.Y + 4, hero.W - bw - 32, 20}, t("wave"), "accent", 12, false, false)
				s.add(Element{Kind: "wave", Box: Rect{hero.X + 12, hero.Y + 25, hero.W - bw - 32, 30}, color: "accent"})
				s.button(Rect{hero.X + hero.W - bw - 10, hero.Y + 15, bw, 34}, t("playCompactWave"), "play_arrow", "play-wave", true)
				cy += 72
			} else {
				heroH := min(240, max(124, content.Y+content.H-cy-16-32-70))
				hero := Rect{content.X, cy, content.W, heroH}
				s.panel(hero, "hero", 24)
				if heroH < 220 || hero.W < 560 {
					s.label(Rect{hero.X + 16, hero.Y + 8, hero.W - 32, 18}, t("wave"), "accent", 12, false, false)
					s.add(Element{Kind: "text", Box: Rect{hero.X + 16, hero.Y + 28, hero.W - 32, 42}, Text: t("waveTitle"), color: "text", size: 18, bold: true, wrap: true})
					s.add(Element{Kind: "wave", Box: Rect{hero.X + 16, hero.Y + 72, hero.W - 32, min(24, hero.H-114)}, color: "accent"})
					bw := min(205, (hero.W-42)*3/5)
					s.button(Rect{hero.X + 16, hero.Y + hero.H - 38, bw, 30}, t("playWave"), "play_arrow", "play-wave", true)
					s.button(Rect{hero.X + 24 + bw, hero.Y + hero.H - 38, min(125, hero.W-bw-40), 30}, t("now"), "", "full", false)
				} else {
					s.label(Rect{hero.X + 28, hero.Y + 20, hero.W - 56, 22}, t("wave"), "accent", 14, false, false)
					s.label(Rect{hero.X + 28, hero.Y + 48, hero.W - 56, 42}, t("waveTitle"), "text", 26, true, false)
					s.add(Element{Kind: "wave", Box: Rect{hero.X + 28, hero.Y + 96, hero.W - 56, 66}, color: "accent"})
					s.button(Rect{hero.X + 28, hero.Y + 180, 220, 40}, t("playWave"), "play_arrow", "play-wave", true)
					s.button(Rect{hero.X + 260, hero.Y + 180, 130, 40}, t("now"), "", "full", false)
				}
				cy += heroH + 16
			}
			// A separate entry keeps discovery available without starting My Wave.
			s.button(Rect{content.X, cy, min(250, content.W), 36}, t("playUnknown"), "explore", "play-unknown", false)
			cy += 48
		}
		if !compact || content.H >= 240 {
			s.label(Rect{content.X, cy, content.W, 28}, t("forYou"), "text", 22, true, false)
			cy += 32
		}
	}
	if v.Page == "settings" {
		on := func(b bool) string {
			if b {
				return "on"
			}
			return "off"
		}
		motion := v.Animations
		if motion == "" {
			motion = "on"
		} else if motion == "system" {
			motion = "systemMotion"
		}
		settings := []struct{ key, action, value string }{{"theme", "theme", v.Theme}, {"language", "language", v.Lang}, {"outputs", "outputs", "change"}, {"quickActions", "quick-actions", "change"}, {"recommend", "toggle-recommend", on(v.Recommend)}, {"autoplay", "toggle-autoplay", on(v.Autoplay)}, {"animations", "cycle-animations", motion}, {"updates", "page:updates", "open"}, {"changelog", "page:changelog", "open"}, {"volume", "volume", ""}}
		visible := max(1, (content.Y+content.H-cy)/58)
		s.MaxScroll = max(0, len(settings)-visible)
		offset := min(max(v.Scroll, 0), s.MaxScroll)
		addScrollIndicator(&s, Rect{content.X + content.W + 6, cy, 4, content.Y + content.H - cy}, offset, s.MaxScroll, visible)
		for i := offset; i < min(len(settings), offset+visible); i++ {
			z := settings[i]
			r := Rect{content.X, cy + (i-offset)*58, content.W, 50}
			s.panel(r, "surface2", 14)
			s.label(Rect{r.X + 16, r.Y, r.W - 150, r.H}, t(z.key), "text", 16, false, false)
			if z.key == "volume" {
				addSlider(&s, Rect{r.X + 125, r.Y + 15, r.W - 150, 20}, v.Volume, "volume")
				continue
			}
			s.add(Element{Kind: "target", Box: r, Action: z.action})
			s.button(Rect{r.X + r.W - 130, r.Y + 7, 118, 36}, t(z.value), "", z.action, false)
		}
		return s
	}
	if v.Page == "themes" || v.Page == "languages" || v.Page == "quick-actions" {
		options := map[string][]string{
			"themes":        {"dark-lime", "dark-ocean", "dark-violet", "dark-amber"},
			"languages":     {"en", "ru"},
			"quick-actions": {"like", "queue", "open-app", "settings", "shuffle"},
		}[v.Page]
		visible := max(1, (content.Y+content.H-cy)/52)
		s.MaxScroll = max(0, len(options)-visible)
		offset := min(max(v.Scroll, 0), s.MaxScroll)
		addScrollIndicator(&s, Rect{content.X + content.W + 6, cy, 4, content.Y + content.H - cy}, offset, s.MaxScroll, visible)
		for i := offset; i < min(len(options), offset+visible); i++ {
			key := options[i]
			r := Rect{content.X, cy + (i-offset)*52, content.W, 44}
			s.panel(r, "surface2", 14)
			s.label(Rect{r.X + 16, r.Y, r.W - 130, r.H}, t(key), "text", 16, false, false)
			action, selected := "choice:"+key, key == v.Theme || key == v.Lang
			if v.Page == "quick-actions" {
				action, selected = "quick:"+key, slices.Contains(v.QuickActions, key)
			}
			if selected {
				s.panel(Rect{r.X, r.Y + 7, 3, r.H - 14}, "accent", 2)
			}
			s.add(Element{Kind: "target", Box: r, Action: action})
			s.button(Rect{r.X + r.W - 108, r.Y + 5, 96, 34}, t(map[bool]string{true: "on", false: "off"}[selected]), "", action, selected)
		}
		return s
	}
	if v.Page == "outputs" {
		if v.OutputStatus != "" {
			s.label(Rect{content.X, cy, content.W, 24}, v.OutputStatus, "muted", 14, false, false)
			cy += 28
		}
		ds := append([]audiodevice.Device{{ID: "", Name: t("systemOutput")}}, v.Outputs...)
		visible := max(1, (content.Y+content.H-cy-48)/52)
		s.MaxScroll = max(0, len(ds)-visible)
		offset := min(max(v.Scroll, 0), s.MaxScroll)
		addScrollIndicator(&s, Rect{content.X + content.W + 6, cy, 4, max(0, content.Y+content.H-cy-48)}, offset, s.MaxScroll, visible)
		for i := offset; i < min(len(ds), offset+visible); i++ {
			d := ds[i]
			r := Rect{content.X, cy + (i-offset)*52, content.W, 44}
			s.panel(r, "surface2", 14)
			s.label(Rect{r.X + 16, r.Y, r.W - 32, r.H}, d.Name, "text", 16, false, false)
			s.add(Element{Kind: "target", Box: r, Action: "output-select:" + d.ID})
			if d.ID == v.SelectedOutput {
				s.panel(Rect{r.X, r.Y + 7, 3, r.H - 14}, "accent", 2)
			}
		}
		s.button(Rect{content.X, cy + min(len(ds), visible)*52 + 4, 120, 38}, t("refresh"), "refresh", "output-refresh", false)
		return s
	}
	if v.Page == "profile" {
		end := addProfilePage(&s, v, Rect{content.X, cy, content.W, 0})
		s.MaxScroll = max(0, end+12-(content.Y+content.H))
		finishScrollingPage(&s, pageStart, content, min(max(0, v.Scroll), s.MaxScroll))
		return s
	}
	if v.Page == "artist" {
		if h < 480 {
			if strings.TrimSpace(v.ArtistSummary) == "" {
				s.panel(Rect{content.X, cy, content.W, 50}, "surface2", 12)
				s.add(Element{Kind: "art", Box: Rect{content.X + 7, cy + 7, 36, 36}, Text: "artist:" + v.Artist, background: "surface3", radius: 7})
				if v.ArtistURL != "" {
					s.button(Rect{content.X + content.W - 106, cy + 9, 100, 32}, t("wiki"), "", "artist-link", false)
				}
				cy += 54
			} else {
				summaryW := max(1, content.W-64)
				lines, _ := wrapLyrics([]lyrictext.Line{{Text: v.ArtistSummary}}, summaryW, 13)
				cardH := max(50, len(lines)*18+16)
				linkH := 0
				if v.ArtistURL != "" {
					linkH = 36
				}
				s.panel(Rect{content.X, cy, content.W, cardH + linkH}, "surface2", 12)
				s.add(Element{Kind: "art", Box: Rect{content.X + 7, cy + 7, 36, 36}, Text: "artist:" + v.Artist, background: "surface3", radius: 7})
				if v.ArtistURL != "" {
					s.button(Rect{content.X + 50, cy + cardH, 100, 30}, t("wiki"), "", "artist-link", false)
				}
				s.add(Element{Kind: "text", Box: Rect{content.X + 50, cy + 8, summaryW, cardH - 12}, Text: v.ArtistSummary, color: "muted", size: 13, wrap: true})
				cy += cardH + linkH + 10
			}
		} else {
			baseH := 96
			if h >= 680 {
				baseH = 112
			}
			artSize := baseH - 20
			textX := content.X + artSize + 24
			textW := content.X + content.W - textX - 12
			lines, _ := wrapLyrics([]lyrictext.Line{{Text: v.ArtistSummary}}, textW, 15)
			cardH := max(baseH, len(lines)*20+49)
			s.panel(Rect{content.X, cy, content.W, cardH}, "surface2", 16)
			s.add(Element{Kind: "art", Box: Rect{content.X + 10, cy + 10, artSize, artSize}, Text: "artist:" + v.Artist, background: "surface3", radius: 12})
			s.add(Element{Kind: "text", Box: Rect{textX, cy + 9, textW, cardH - 49}, Text: v.ArtistSummary, color: "text", size: 15, wrap: true})
			if v.ArtistURL != "" {
				s.button(Rect{textX, cy + cardH - 36, min(260, textW), 30}, t("openWiki"), "", "artist-link", false)
			}
			cy += cardH + 14
		}
		likeKey, dislikeKey := "likeArtist", "dislikeArtist"
		if v.ArtistRating == 1 {
			likeKey = "unlikeArtist"
		}
		if v.ArtistRating == -1 {
			dislikeKey = "undoDislikeArtist"
		}
		ratingWidth := min(220, (content.W-8)/2)
		s.button(Rect{content.X, cy, ratingWidth, 34}, t(likeKey), "thumb_up", "artist-like", v.ArtistRating == 1)
		s.button(Rect{content.X + ratingWidth + 8, cy, ratingWidth, 34}, t(dislikeKey), "thumb_down", "artist-dislike", v.ArtistRating == -1)
		cy += 44
		if len(v.Tracks) > 0 {
			bh := 38
			if compact {
				bh = 30
			}
			s.button(Rect{content.X, cy, 150, bh}, t("playAll"), "play_arrow", "play-artist", true)
			count := fmt.Sprintf(t("trackCount"), len(v.Tracks))
			if v.ArtistLoading {
				count += " · " + t("loading")
			}
			s.label(Rect{content.X + 166, cy, max(0, content.W-166), bh}, count, "muted", 14, false, false)
			cy += bh + 6
		}
	}
	busy := v.Page == "search" && v.Searching || v.Page == "artist" && v.ArtistLoading ||
		(v.Page == "home" || v.Page == "wave") && v.Ranking ||
		v.Scanning && slices.Contains([]string{"home", "library", "wave"}, v.Page)
	if busy && len(v.Tracks) == 0 {
		status := t("loading")
		if v.Page == "search" && v.Searching {
			status = t("searching")
		}
		if v.Scanning && v.Page != "artist" && v.Page != "search" {
			status = t("scan")
		}
		s.label(Rect{content.X, cy, content.W, 26}, status, "muted", 14, false, false)
		cy += 28
	}
	if v.Notice != "" {
		s.label(Rect{content.X, cy, content.W, 28}, v.Notice, "muted", 14, false, false)
		cy += 30
	}
	if len(v.Tracks) == 0 && !busy {
		s.label(Rect{content.X, cy, content.W, 40}, t("empty"), "muted", 16, false, false)
	}
	rowH, rowSize := 78, 70
	if compact {
		rowH, rowSize = 62, 56
	}
	// Measure the entire page, including its heading and artist/hero cards.
	// Only construct rows near the viewport, even for very large libraries.
	end := cy
	for _, e := range s.Items[pageStart:] {
		end = max(end, e.Box.Y+e.Box.H)
	}
	if len(v.Tracks) > 0 {
		end = max(end, cy+(len(v.Tracks)-1)*rowH+rowSize)
	}
	s.MaxScroll = max(0, end+12-(content.Y+content.H))
	offset := min(max(0, v.Scroll), s.MaxScroll)
	first := max(0, (content.Y+offset-cy)/rowH)
	last := min(len(v.Tracks), max(0, (content.Y+content.H+offset-cy+rowH-1)/rowH))
	for i := first; i < last; i++ {
		z := v.Tracks[i]
		r := Rect{content.X, cy + i*rowH, content.W, rowSize}
		s.add(Element{Kind: "row", Box: r, background: "surface2", radius: 18, Action: "play:" + z.ID, Text: map[bool]string{true: "current", false: ""}[v.HasCurrent && z.ID == v.Current.ID]})
		artSize, textX, titleY, titleH, artistY, actionY := 52, 76, 9, 27, 37, 16
		actionW, actionH, actionStart := 36, 38, r.W-184
		titleWidth := r.W - textX - 194
		artistLimit := r.W - 194
		if compact {
			artSize, textX, titleY, titleH, artistY, actionY = 42, 62, 3, 24, 29, 27
			actionW, actionH, actionStart = 28, 28, r.W-136
			titleWidth, artistLimit = r.W-textX-12, r.W-142
		}
		if v.Page == "wave" {
			step := 44
			if compact {
				step = 34
			}
			actionStart -= step
			artistLimit -= step
			if !compact {
				titleWidth -= step
			}
		}
		s.add(Element{Kind: "art", Box: Rect{r.X + 9, r.Y + (r.H-artSize)/2, artSize, artSize}, Text: z.ID, background: "surface3", radius: 10})
		s.label(Rect{r.X + textX, r.Y + titleY, max(0, titleWidth), titleH}, domain.TrackSearchTitle(z.Title), "text", 16, true, false)
		addArtistLinks(&s, z, Rect{r.X + textX, r.Y + artistY, max(0, artistLimit-textX), 23}, 13)
		actionStep := 44
		if compact {
			actionStep = 34
		}
		s.flatButton(Rect{r.X + actionStart, r.Y + actionY, actionW, actionH}, "lyrics", "lyrics-for:"+z.ID, false)
		s.flatButton(Rect{r.X + actionStart + actionStep, r.Y + actionY, actionW, actionH}, likeIcon(z.Liked), "like:"+z.ID, z.Liked)
		s.flatButton(Rect{r.X + actionStart + 2*actionStep, r.Y + actionY, actionW, actionH}, DislikeIcon(z.Disliked), "dislike:"+z.ID, z.Disliked)
		icon := "play_arrow"
		if z.Path == "" && z.StreamURL == "" {
			icon = "open_in_new"
		}
		s.flatButton(Rect{r.X + actionStart + 3*actionStep, r.Y + actionY, actionW, actionH}, icon, "play:"+z.ID, true)
		if v.Page == "wave" {
			s.flatButton(Rect{r.X + actionStart + 4*actionStep, r.Y + actionY, actionW, actionH}, "info_outline", "why:"+z.ID, false)
		}
	}
	finishScrollingPage(&s, pageStart, content, offset)
	if v.Page == "intro" { /* intro is rendered as an overlay by the controller */
	}
	return s
}

func finishScrollingPage(s *Scene, start int, viewport Rect, offset int) {
	s.ScrollArea, s.PixelScroll = viewport, true
	items := s.Items[:start]
	for _, e := range s.Items[start:] {
		e.Box.Y -= offset
		if e.Box.Y >= viewport.Y+viewport.H || e.Box.Y+e.Box.H <= viewport.Y {
			continue
		}
		e.clip = viewport
		items = append(items, e)
	}
	s.Items = items
	if s.MaxScroll == 0 {
		return
	}
	rail := Rect{viewport.X + viewport.W + 6, viewport.Y, 4, viewport.H}
	s.panel(rail, "surface3", 2)
	h := min(rail.H, max(20, rail.H*rail.H/(rail.H+s.MaxScroll)))
	y := rail.Y + (rail.H-h)*offset/s.MaxScroll
	s.panel(Rect{rail.X, y, rail.W, h}, "muted", 2)
}

func addArtistLinks(s *Scene, t domain.Track, area Rect, size int) {
	x := area.X
	names := domain.ArtistNames(t)
	for i, name := range names {
		available := area.X + area.W - x
		reserve := (len(names) - i - 1) * 40
		width := min(available, max(24, min(len([]rune(name))*(size+2)/2+8, available-reserve)))
		if width < 12 {
			break
		}
		s.add(Element{Kind: "text", Box: Rect{x, area.Y, width, area.H}, Text: name, color: "muted", size: size, Action: "artist:" + name})
		x += width
		if i < len(names)-1 {
			if x+16 >= area.X+area.W {
				break
			}
			s.label(Rect{x, area.Y, 16, area.H}, "·", "muted", size, false, true)
			x += 16
		}
	}
}

func addScrollIndicator(s *Scene, area Rect, offset, maximum, visible int) {
	if area.H < 20 || maximum <= 0 || visible <= 0 {
		return
	}
	s.panel(area, "surface3", 2)
	height := min(area.H, max(20, area.H*visible/(visible+maximum)))
	y := area.Y + (area.H-height)*min(max(offset, 0), maximum)/maximum
	s.panel(Rect{area.X, y, area.W, height}, "muted", 2)
}

func addBottomPlayer(s *Scene, v View, w, h, bottom int) {
	r := Rect{14, h - bottom - 12, w - 28, bottom}
	s.playerBounds, s.playerStart = r, len(s.Items)
	s.panel(r, "surface2", 22)
	if v.narrowPane || w < 760 {
		s.add(Element{Kind: "art", Box: Rect{r.X + 10, r.Y + 10, 42, 42}, Text: v.Current.ID, background: "surface3", radius: 9})
		labelW := max(30, w-260)
		s.label(Rect{r.X + 60, r.Y + 8, labelW, 24}, domain.TrackSearchTitle(v.Current.Title), "text", 14, true, false)
		s.label(Rect{r.X + 60, r.Y + 32, labelW, 20}, v.Current.Artist, "muted", 12, false, false)
		s.add(Element{Kind: "target", Box: Rect{r.X + 8, r.Y + 6, 52 + labelW, 48}, Action: "full"})
		s.flatButton(Rect{w - 158, r.Y + 13, 30, 36}, "lyrics", "toggle-lyrics", v.lyricsOpen)
		s.flatButton(Rect{w - 120, r.Y + 13, 30, 36}, "skip_previous", "previous", false)
		s.button(Rect{w - 86, r.Y + 10, 38, 40}, "", playIcon(v.Playing, v.Loading), "toggle", true)
		s.flatButton(Rect{w - 44, r.Y + 13, 30, 36}, "skip_next", "next", false)
		addSeek(s, v, Rect{r.X + 16, r.Y + 59, r.W - 32, 16})
		s.playerEnd = len(s.Items)
		return
	}
	s.add(Element{Kind: "art", Box: Rect{r.X + 14, r.Y + 14, 52, 52}, Text: v.Current.ID, background: "surface3", radius: 10})
	leftEnd := max(184, min(300, w/5+20))
	s.label(Rect{r.X + 78, r.Y + 13, leftEnd - r.X - 86, 25}, domain.TrackSearchTitle(v.Current.Title), "text", 15, true, false)
	artist := v.Current.Artist
	if v.Loading {
		artist = localize.Translate("loading", v.Lang)
	}
	s.label(Rect{r.X + 78, r.Y + 38, leftEnd - r.X - 86, 22}, artist, "muted", 12, false, false)
	s.add(Element{Kind: "target", Box: Rect{r.X + 12, r.Y + 10, leftEnd - r.X - 20, 58}, Action: "full"})
	rightStart := w - 322
	cx := w / 2
	if cx-110 < leftEnd+4 || cx+110 > rightStart-8 {
		cx = (leftEnd + rightStart) / 2
	}
	for i, a := range []struct{ icon, action string }{{"shuffle", "shuffle"}, {"skip_previous", "previous"}, {playIcon(v.Playing, v.Loading), "toggle"}, {"skip_next", "next"}, {"repeat", "repeat"}} {
		s.button(Rect{cx - 110 + i*44, r.Y + 8, 38, 36}, "", a.icon, a.action, i == 2)
	}
	// Keep the seek target clear of the adjacent control groups.
	seekWidth := min(420, max(100, 2*min(cx-leftEnd-8, rightStart-cx-8)))
	addTimedSeek(s, v, Rect{cx - seekWidth/2, r.Y + 51, seekWidth, 20})
	s.flatButton(Rect{w - 322, r.Y + 17, 38, 38}, "lyrics", "toggle-lyrics", v.lyricsOpen)
	s.flatButton(Rect{w - 276, r.Y + 17, 38, 38}, "queue_music", "queue", false)
	s.flatButton(Rect{w - 230, r.Y + 17, 38, 38}, "picture_in_picture_alt", "mini", false)
	s.flatButton(Rect{w - 184, r.Y + 17, 38, 38}, "volume_up", "mute", false)
	addSlider(s, Rect{w - 138, r.Y + 29, 100, 18}, v.Volume, "volume")
	s.playerEnd = len(s.Items)
}

// The full player reflows vertically when a lyrics pane reduces its width.
func addCompactFullPlayer(s *Scene, v View, w, h int) {
	s.flatButton(Rect{w - 92, 22, 38, 44}, DislikeIcon(v.Current.Disliked), "dislike-current", v.Current.Disliked)
	s.flatButton(Rect{w - 48, 22, 38, 44}, likeIcon(v.Current.Liked), "like-current", v.Current.Liked)
	buttonH := 0
	if !v.lyricsOpen {
		buttonH = 38
	}
	title := domain.TrackSearchTitle(v.Current.Title)
	lines, _ := wrapLyrics([]lyrictext.Line{{Text: title}}, w-48, 22)
	titleH := 30
	if len(lines) > 1 && h >= 440 {
		titleH = 56
	}
	art := max(64, min(300, min(w-48, h-264-buttonH-(titleH-30))))
	total := art + 26 + titleH + 24 + buttonH + 50 + 24 + 16
	y := max(74, (h+66-total)/2)
	if v.HasCurrent {
		s.add(Element{Kind: "art", Box: Rect{(w - art) / 2, y, art, art}, Text: v.Current.ID, background: "surface2", radius: 16})
	} else {
		s.panel(Rect{(w - art) / 2, y, art, art}, "surface2", 16)
	}
	y += art + 8
	s.add(Element{Kind: "wave", Box: Rect{24, y, w - 48, 18}, Text: "player", color: "accent"})
	y += 22
	s.add(Element{Kind: "text", Box: Rect{24, y, w - 48, titleH}, Text: title, color: "text", size: 22, bold: true, center: true, wrap: titleH > 30})
	y += titleH
	s.label(Rect{24, y, w - 48, 22}, v.Current.Artist, "muted", 15, false, true)
	y += 24
	if !v.lyricsOpen {
		s.button(Rect{(w - 140) / 2, y, 140, 32}, localize.Translate("lyrics", v.Lang), "lyrics", "lyrics", false)
		y += buttonH
	}
	cx := w / 2
	s.flatButton(Rect{cx - 78, y + 4, 36, 40}, "skip_previous", "previous", false)
	s.button(Rect{cx - 22, y, 44, 44}, "", playIcon(v.Playing, v.Loading), "toggle", true)
	s.flatButton(Rect{cx + 42, y + 4, 36, 40}, "skip_next", "next", false)
	y += 50
	addTimedSeek(s, v, Rect{24, y, w - 48, 20})
}

func playIcon(playing, loading bool) string {
	if loading {
		return "hourglass_empty"
	}
	if playing {
		return "pause"
	}
	return "play_arrow"
}
func titleLineCount(title string, width, size int) int {
	if width <= 0 {
		return 1
	}
	lines, used := 1, 0
	limit := max(1, (width-12)*1000/max(1, size))
	for _, word := range strings.Fields(title) {
		wordWidth := 0
		for _, r := range word {
			wordWidth += lyrictext.RuneWidth(r)
		}
		if used > 0 && used+380+wordWidth > limit {
			lines++
			used = 0
		}
		if used > 0 {
			used += 380
		}
		used += wordWidth
		if used > limit {
			lines += (used - 1) / limit
			used %= limit
		}
	}
	return min(5, lines)
}
func addTimedSeek(s *Scene, v View, r Rect) {
	s.add(Element{Kind: "time", Box: Rect{r.X, r.Y, 38, r.H}, Text: "elapsed", color: "muted", size: 12})
	if v.Duration > 0 && !math.IsNaN(v.Duration) && !math.IsInf(v.Duration, 0) {
		s.add(Element{Kind: "time", Box: Rect{r.X + r.W - 38, r.Y, 38, r.H}, Text: "duration", color: "muted", size: 12, center: true})
	} else {
		s.label(Rect{r.X + r.W - 38, r.Y, 38, r.H}, "—", "muted", 12, false, true)
	}
	addSeek(s, v, Rect{r.X + 44, r.Y, max(1, r.W-88), r.H})
}
func addSeek(s *Scene, v View, r Rect) {
	if !v.HasCurrent || v.Duration <= 0 || math.IsNaN(v.Duration) || math.IsInf(v.Duration, 0) {
		s.panel(Rect{r.X, r.Y + r.H/2 - 2, r.W, 4}, "surface3", 2)
		return
	}
	s.add(Element{Kind: "seekbar", Box: r})
	s.add(Element{Kind: "target", Box: Rect{r.X, r.Y - 5, r.W, r.H + 10}, Action: "seek"})
}
func addSlider(s *Scene, r Rect, f float64, action string) {
	f = max(0, min(1, f))
	s.Volume = f
	s.add(Element{Kind: "slider", Box: r, Text: action})
	s.add(Element{Kind: "target", Box: Rect{r.X, r.Y - 5, r.W, r.H + 10}, Action: action})
}
