package ui

import (
	"slices"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

func tr(v View, key string) string { return localize.Translate(key, v.Lang) }

func BuildScene(v View, w, h int) Scene {
	s := Scene{Width: w, Height: h, Volume: v.Volume}
	if w < 100 || h < 100 {
		return s
	}
	s.plate(Rect{0, 0, w, h}, "bg", 0)
	switch v.Page {
	case "mini":
		compactDeck(&s, v, w, h)
		return s
	case "intro":
		welcomePage(&s, v, w, h)
		return s
	case "qr":
		transferPage(&s, v, w, h)
		return s
	case "full":
		listeningRoom(&s, v, w, h)
		return s
	case "lyrics":
		return lyricsPage(v, w, h)
	}
	header(&s, v, w)
	navigation(&s, v, w)
	dock := 0
	if v.HasCurrent {
		dock = 92
		bottomDeck(&s, v, w, h, dock)
	}
	contentW := min(1120, max(1, w-48))
	area := Rect{(w - contentW) / 2, 96, contentW, max(1, h-96-dock-12)}
	start := len(s.Items)
	bottom := pageContent(&s, v, area)
	s.scrollFrom(start, area, v.Scroll, bottom)
	return s
}

func header(s *Scene, v View, w int) {
	s.plate(Rect{0, 0, w, 48}, "surface", 0)
	s.add(Element{Kind: "logo", Box: Rect{16, 8, 32, 32}})
	s.text(Rect{56, 4, 115, 24}, "Caolis", "text", 18, true, false)
	s.text(Rect{57, 26, 115, 16}, tr(v, "personal"), "muted", 11, false, false)
	searchW := min(470, max(120, w-380))
	x := max(190, (w-searchW)/2)
	s.plate(Rect{x, 6, searchW, 36}, "surface2", 18)
	s.add(Element{Kind: "icon", Box: Rect{x + 12, 13, 22, 22}, Text: "search", color: "muted", size: 20})
	s.Search = Rect{x + 42, 10, searchW - 52, 26}
	s.add(Element{Kind: "target", Box: Rect{x, 6, searchW, 36}, Action: "focus-search"})
	for i, a := range []struct{ icon, action string }{{"picture_in_picture_alt", "mini"}, {"settings", "settings"}, {"account_circle", "profile"}} {
		s.icon(Rect{w - 132 + i*40, 6, 36, 36}, a.icon, a.action, false)
	}
}

func navigation(s *Scene, v View, w int) {
	s.plate(Rect{0, 48, w, 38}, "surface", 0)
	s.plate(Rect{0, 85, w, 1}, "surface3", 0)
	x := max(20, (w-672)/2)
	if w < 700 {
		x = 20
	}
	for _, n := range []struct {
		page, icon string
		width      int
	}{
		{"home", "home", 112}, {"search", "search", 112}, {"wave", "graphic_eq", 144},
		{"liked", "favorite_border", 148}, {"library", "library_music", 140},
	} {
		width := n.width
		if w < 700 {
			width = max(36, (w-40)/5-4)
		}
		b := Rect{x, 49, width, 34}
		if v.Page == n.page {
			s.plate(b, "surface2", 8)
			s.plate(Rect{x + 8, 81, width - 16, 2}, "accent", 1)
		}
		fg := "muted"
		if v.Page == n.page {
			fg = "text"
		}
		if w < 700 {
			s.add(Element{Kind: "icon", Box: Rect{x + (width-20)/2, 56, 20, 20}, Text: n.icon, color: fg, size: 20})
		} else {
			s.add(Element{Kind: "icon", Box: Rect{x + 12, 56, 20, 20}, Text: n.icon, color: fg, size: 20})
			s.text(Rect{x + 40, 49, width - 44, 34}, tr(v, n.page), fg, 14, v.Page == n.page, false)
		}
		s.add(Element{Kind: "target", Box: b, Action: "page:" + n.page})
		x += width + 4
	}
}

func pageContent(s *Scene, v View, a Rect) int {
	titles := map[string]string{"home": "homeTitle", "search": "searchTitle", "wave": "wave", "liked": "liked",
		"library": "library", "artist": "artist", "settings": "settings", "profile": "profile", "queue": "queue",
		"themes": "theme", "languages": "language", "outputs": "outputs", "quick-actions": "quickActions",
		"statistics": "statistics", "why": "why", "changelog": "changelog", "updates": "updates", "favorite-artists": "favoriteArtists"}
	title := tr(v, titles[v.Page])
	if v.Page == "artist" {
		title = v.Artist
	}
	if title == "" {
		title = tr(v, "homeTitle")
	}
	x := a.X
	if slices.Contains([]string{"artist", "settings", "profile", "queue", "themes", "languages", "outputs", "quick-actions", "statistics", "why", "changelog", "updates", "favorite-artists"}, v.Page) {
		s.icon(Rect{x, a.Y + 2, 36, 36}, "arrow_back", "back", false)
		x += 48
	}
	s.text(Rect{x, a.Y, a.X + a.W - x, 40}, title, "text", 30, true, false)
	y := a.Y + 52
	if v.Page == "home" && a.H > 330 {
		s.text(Rect{x, y - 2, a.W, 22}, tr(v, "homeSub"), "muted", 15, false, false)
		y += 28
	}
	switch v.Page {
	case "home":
		s.text(Rect{a.X, y, max(1, a.W-248), 30}, tr(v, "forYou"), "text", 21, true, false)
		if a.W >= 500 {
			s.control(Rect{a.X + a.W - 240, y, 240, 32}, tr(v, "playUnknown"), "explore", "play-unknown", false)
		}
		y += 40
		s.text(Rect{a.X, y, a.W, 24}, tr(v, "forYouSub"), "muted", 15, false, false)
		y += 32
		if a.W < 500 {
			s.control(Rect{a.X, y, min(240, a.W), 32}, tr(v, "playUnknown"), "explore", "play-unknown", false)
			y += 40
		}
	case "wave":
		y = recordFeature(s, v, Rect{a.X, y, a.W, 190}) + 20
		s.text(Rect{a.X, y, a.W, 30}, tr(v, "waveTracks"), "text", 21, true, false)
		y += 38
	case "liked":
		s.control(Rect{a.X, y, 220, 36}, tr(v, "favoriteArtists"), "person", "page:favorite-artists", false)
		y += 48
	case "favorite-artists":
		return favoriteArtistsPage(s, v, Rect{a.X, y, a.W, 0})
	case "library":
		s.control(Rect{a.X, y, 220, 36}, tr(v, "folder"), "create_new_folder", "folder", false)
		y += 48
	case "artist":
		y = artistPage(s, v, Rect{a.X, y, a.W, 0})
	case "settings", "themes", "languages", "outputs", "quick-actions", "updates":
		return settingsPage(s, v, Rect{a.X, y, a.W, 0})
	case "profile":
		return profilePage(s, v, Rect{a.X, y, a.W, 0})
	case "statistics", "why", "changelog":
		for _, line := range v.InfoLines {
			n := max(48, len(wrapText(line, a.W-32, 15))*22+20)
			s.plate(Rect{a.X, y, a.W, n}, "surface", 10)
			s.add(Element{Kind: "text", Box: Rect{a.X + 16, y + 8, a.W - 32, n - 16}, Text: line, color: "text", size: 15, wrap: true})
			y += n + 8
		}
		return y
	}
	if v.Notice != "" {
		s.text(Rect{a.X, y, a.W, 28}, v.Notice, "muted", 14, false, false)
		y += 32
	}
	if v.Searching && v.Page == "search" || v.Ranking && (v.Page == "home" || v.Page == "wave") || v.Scanning {
		if len(v.Tracks) == 0 {
			s.text(Rect{a.X, y, a.W, 30}, tr(v, "loading"), "muted", 15, false, false)
			y += 34
		}
	} else if len(v.Tracks) == 0 {
		s.text(Rect{a.X, y, a.W, 36}, tr(v, "empty"), "muted", 15, false, false)
		y += 40
	}
	first := max(0, (v.Scroll-(y-a.Y))/64-1)
	last := min(len(v.Tracks), max(first, (v.Scroll+a.H+a.Y-y)/64+2))
	for i := first; i < last; i++ {
		trackLine(s, v, v.Tracks[i], Rect{a.X, y + i*64, a.W, 58})
	}
	return y + len(v.Tracks)*64
}

func recordFeature(s *Scene, v View, r Rect) int {
	s.plate(r, "hero", 16)
	artW := 0
	if r.W >= 640 {
		artW = min(300, r.W/3)
		s.add(Element{Kind: "sleeve", Box: Rect{r.X + r.W - artW - 16, r.Y + 12, artW, r.H - 24}})
	}
	textW := max(1, r.W-artW-52)
	s.text(Rect{r.X + 24, r.Y + 16, textW, 24}, tr(v, "wave"), "accent", 14, true, false)
	s.text(Rect{r.X + 24, r.Y + 44, textW, 36}, tr(v, "waveTitle"), "text", 24, true, false)
	s.add(Element{Kind: "text", Box: Rect{r.X + 24, r.Y + 82, textW, 54}, Text: tr(v, "waveAbout"), color: "muted", size: 15, wrap: true})
	s.control(Rect{r.X + 24, r.Y + r.H - 48, min(230, textW), 36}, tr(v, "playWave"), "play_arrow", "play-wave", true)
	return r.Y + r.H
}

func trackLine(s *Scene, v View, t domain.Track, r Rect) {
	bg := "bg"
	if v.HasCurrent && t.ID == v.Current.ID {
		bg = "selected"
	}
	s.plate(r, bg, 6)
	s.plate(Rect{r.X + 60, r.Y + r.H - 1, r.W - 60, 1}, "surface3", 0)
	s.add(Element{Kind: "art", Box: Rect{r.X + 5, r.Y + 5, 48, 48}, Text: t.ID, background: "surface3", radius: 5})
	controls := 144
	if v.Page == "wave" {
		controls += 36
	}
	textW := max(1, r.W-controls-72)
	s.text(Rect{r.X + 66, r.Y + 4, textW, 26}, domain.TrackSearchTitle(t.Title), "text", 16, true, false)
	x := r.X + 66
	names := domain.ArtistNames(t)
	for i, name := range names {
		available := r.X + 66 + textW - x
		if available < 16 {
			break
		}
		width := min(available, artistLabelWidth(name))
		s.add(Element{Kind: "text", Box: Rect{x, r.Y + 30, width, 22}, Text: name, color: "muted", size: 13, Action: "artist:" + name})
		x += width
		if i < len(names)-1 {
			s.text(Rect{x, r.Y + 30, 12, 22}, "·", "muted", 13, false, true)
			x += 12
		}
	}
	x = r.X + r.W - controls
	s.icon(Rect{x, r.Y + 9, 32, 40}, "lyrics", "lyrics-for:"+t.ID, false)
	s.icon(Rect{x + 36, r.Y + 9, 32, 40}, likeIcon(t.Liked), "like:"+t.ID, t.Liked)
	s.icon(Rect{x + 72, r.Y + 9, 32, 40}, DislikeIcon(t.Disliked), "dislike:"+t.ID, t.Disliked)
	icon := "play_arrow"
	if t.Path == "" && t.StreamURL == "" {
		icon = "open_in_new"
	}
	s.icon(Rect{x + 108, r.Y + 9, 32, 40}, icon, "play:"+t.ID, false)
	if v.Page == "wave" {
		s.icon(Rect{x + 144, r.Y + 9, 32, 40}, "info_outline", "why:"+t.ID, false)
	}
}

// Account for wide Cyrillic and Latin glyphs and text rendering margins.
func artistLabelWidth(name string) int {
	return max(48, len([]rune(name))*11+16)
}
