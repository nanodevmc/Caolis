package ui

import (
	"fmt"
	"math"
	"strings"

	audiodevice "github.com/nanodevmc/caolis/windows/internal/app/audiodevice"

	"github.com/nanodevmc/caolis/internal/domain"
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
	QRPart, QRParts                                         int
	QRLegacy, QRCanLegacy                                   bool
	Tray, Recommend, Autoplay, Shuffle, Repeat              bool
	UISounds                                                bool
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

func finishScrollingPage(s *Scene, start int, viewport Rect, offset int) {
	s.ScrollArea, s.PixelScroll = viewport, true
	items := s.Items[:start]
	for _, e := range s.Items[start:] {
		e.Box.Y -= offset
		if e.Box.Y >= viewport.Y+viewport.H || e.Box.Y+e.Box.H <= viewport.Y {
			continue
		}
		e.clip = viewport
		if e.Kind == "panel" {
			e.Box = e.Box.Intersect(viewport)
		}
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
