package ui

import (
	"math"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/audiodevice"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

// Coordinates are in 96-DPI units. The same scene drives painting and input.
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
	Kind, Text, Action                  string
	Box, clip                           Rect
	color, background                   string
	size, radius                        int
	artSize, artRadius                  int
	bold, center, hasIcon, wrap         bool
	moving                              bool
	fade                                float64
	fadeBg                              string
	lyricStart, lyricEnd                float64
	lyricOffset, lyricChars, lyricTotal int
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
type View struct {
	lyricsOpen                                                                      bool
	Page, Lang, Theme, Query, Notice, Artist, Profile                               string
	ArtistSummary, ArtistURL                                                        string
	ArtistRating                                                                    int
	OutputStatus                                                                    string
	Tracks                                                                          []domain.Track
	Current                                                                         domain.Track
	HasCurrent, Playing, Loading, Searching, Scanning, Wave, Ranking, ArtistLoading bool
	Position, Duration, Volume                                                      float64
	Levels                                                                          [64]float64
	Scroll                                                                          int
	LyricLines                                                                      []lyrictext.Line
	WrappedLyrics                                                                   []lyricDisplayLine
	LyricStarts                                                                     []int
	LyricsWrapped, LyricLoading                                                     bool
	Intro                                                                           int
	Qr                                                                              string
	QRPart, QRParts                                                                 int
	QRLegacy, QRCanLegacy                                                           bool
	Tray, Recommend, Autoplay, Shuffle, Repeat, UISounds                            bool
	Outputs                                                                         []audiodevice.Device
	SelectedOutput                                                                  string
	OverlayPage, LyricTitle, LyricArtist, LyricSource                               string
	OverlayScroll                                                                   int
	LyricFollows                                                                    bool
	Animations                                                                      string
	QuickActions, ProfileLanguages, ProfileArtists, ProfileGenres, FavoriteArtists  []string
	ProfilePlays, ProfileTracks                                                     int
	InfoLines                                                                       []string
	AppVersion, UpdateStatus                                                        string
	UpdateAvailable, UpdateInstallable, UpdateBusy                                  bool
}

func (s *Scene) add(e Element) {
	if e.Box.W > 0 && e.Box.H > 0 {
		s.Items = append(s.Items, e)
	}
}
func (s *Scene) plate(r Rect, color string, radius int) {
	s.add(Element{Kind: "panel", Box: r, background: color, radius: radius})
}
func (s *Scene) text(r Rect, value, color string, size int, bold, center bool) {
	s.add(Element{Kind: "text", Box: r, Text: value, color: color, size: size, bold: bold, center: center})
}
func (s *Scene) control(r Rect, label, icon, action string, primary bool) {
	bg, fg := "surface2", "text"
	if primary {
		bg, fg = "accent", "onAccent"
	}
	if icon != "" {
		radius := min(8, r.H/2)
		if label == "" {
			radius = min(r.W, r.H) / 2
		}
		s.plate(r, bg, radius)
		x := r.X + 10
		if label == "" {
			x = r.X + (r.W-24)/2
		}
		s.add(Element{Kind: "icon", Box: Rect{x, r.Y + (r.H-24)/2, 24, 24}, Text: icon, color: fg, size: 22})
		if label != "" {
			s.text(Rect{x + 30, r.Y, max(1, r.X+r.W-x-36), r.H}, label, fg, 14, true, false)
		}
	} else {
		s.plate(r, bg, min(10, r.H/2))
		s.text(r, label, fg, 14, true, true)
	}
	s.add(Element{Kind: "target", Box: r, Action: action})
}
func (s *Scene) icon(r Rect, icon, action string, active bool) {
	fg := "muted"
	if active {
		fg = "accent"
		s.plate(r, "surface3", 10)
	}
	s.add(Element{Kind: "icon", Box: r, Text: icon, color: fg, size: 22})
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
func (s Scene) Focusable(i int) bool {
	e := s.Items[i]
	if s.DrawerBounds != (Rect{}) && i < s.drawerStart && s.DrawerBounds.Has(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2) {
		return false
	}
	return e.Action != "" && e.Action != "lyrics-panel" && (e.clip == (Rect{}) || e.clip.Has(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2))
}
func WheelScrollStep(delta int, pixels bool) int {
	n := max(1, max(delta, -delta)/120)
	if pixels {
		return 72 * n
	}
	return 3 * n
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
func SeekPixel(position, duration float64, width int) int {
	if duration <= 0 || width <= 0 || math.IsNaN(position) || math.IsNaN(duration) || math.IsInf(duration, 0) {
		return 0
	}
	return int(float64(width) * max(0, min(1, position/duration)))
}
func clockText(t float64) string {
	if t < 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		t = 0
	}
	return fmtClock(int(t))
}
func fmtClock(n int) string {
	seconds := []byte{'0' + byte(n/10%6), '0' + byte(n%10)}
	return integerString(n/60) + ":" + string(seconds)
}
func integerString(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return integerString(n/10) + string(rune('0'+n%10))
}
func DislikeIcon(on bool) string {
	if on {
		return "thumb_down"
	}
	return "thumb_down_off_alt"
}
func likeIcon(on bool) string {
	if on {
		return "favorite"
	}
	return "favorite_border"
}
func playIcon(v View) string {
	if v.Loading {
		return "hourglass_empty"
	}
	if v.Playing {
		return "pause"
	}
	return "play_arrow"
}
func (s *Scene) scrollFrom(start int, area Rect, offset, bottom int) {
	s.ScrollArea, s.PixelScroll = area, true
	s.MaxScroll = max(0, bottom-area.Y-area.H+16)
	offset = min(max(0, offset), s.MaxScroll)
	out := s.Items[:start]
	for _, e := range s.Items[start:] {
		e.Box.Y -= offset
		if b := e.Box.Intersect(area); b.W > 0 && b.H > 0 {
			e.clip = area
			out = append(out, e)
		}
	}
	s.Items = out
	if s.MaxScroll > 0 {
		x := area.X + area.W + 6
		s.plate(Rect{x, area.Y, 3, area.H}, "surface3", 1)
		h := max(20, area.H*area.H/(area.H+s.MaxScroll))
		s.plate(Rect{x, area.Y + (area.H-h)*offset/s.MaxScroll, 3, h}, "muted", 1)
	}
}
func (s *Scene) seek(r Rect, v View) {
	s.add(Element{Kind: "time", Box: Rect{r.X, r.Y, 38, r.H}, Text: "elapsed", color: "muted", size: 12})
	s.add(Element{Kind: "time", Box: Rect{r.X + r.W - 38, r.Y, 38, r.H}, Text: "duration", color: "muted", size: 12, center: true})
	if !v.HasCurrent {
		return
	}
	// Keep the bar in the scene while a stream's duration is being resolved.
	b := Rect{r.X + 44, r.Y, max(1, r.W-88), r.H}
	s.add(Element{Kind: "seekbar", Box: b})
	s.add(Element{Kind: "target", Box: Rect{b.X, b.Y - 4, b.W, b.H + 8}, Action: "seek"})
}
func (s *Scene) slider(r Rect, volume float64) {
	s.Volume = max(0, min(1, volume))
	s.add(Element{Kind: "slider", Box: r, Text: "volume"})
	s.add(Element{Kind: "target", Box: Rect{r.X, r.Y - 4, r.W, r.H + 8}, Action: "volume"})
}

// Motion timings are shared with the host's invalidation scheduler.
const PlayerTransitionDuration = 340 * time.Millisecond
const DrawerTransitionDuration = 220 * time.Millisecond
