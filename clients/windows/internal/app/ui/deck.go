package ui

import (
	"github.com/nanodevmc/caolis/core/domain"
)

func bottomDeck(s *Scene, v View, w, h, height int) {
	b := Rect{0, h - height, w, height}
	s.playerBounds, s.playerStart = b, len(s.Items)
	s.plate(Rect{8, b.Y + 4, max(1, w-16), height - 12}, "surface3", 18)
	s.plate(Rect{9, b.Y + 5, max(1, w-18), height - 14}, "surface", 17)
	s.add(Element{Kind: "art", Box: Rect{16, b.Y + 14, 64, 64}, Text: v.Current.ID, background: "surface3", radius: 9})
	left := min(300, max(160, w/4))
	s.text(Rect{92, b.Y + 14, left - 86, 30}, domain.TrackSearchTitle(v.Current.Title), "text", 17, true, false)
	s.text(Rect{92, b.Y + 44, left - 86, 24}, v.Current.Artist, "muted", 13, false, false)
	s.add(Element{Kind: "target", Box: Rect{12, b.Y + 8, left - 12, 72}, Action: "full"})
	cx := w / 2
	deckControls(s, v, cx, b.Y+7)
	span := min(400, max(80, 2*min(cx-left-8, w-154-cx-8)))
	s.seek(Rect{cx - span/2, b.Y + 52, span, 20}, v)
	for i, a := range []struct{ icon, action string }{{"lyrics", "toggle-lyrics"}, {"queue_music", "queue"}, {"picture_in_picture_alt", "mini"}} {
		s.icon(Rect{w - 116 + i*36, b.Y + 24, 32, 36}, a.icon, a.action, a.action == "toggle-lyrics" && v.Page == "lyrics")
	}
	if w >= 960 {
		s.icon(Rect{w - 238, b.Y + 24, 32, 36}, "volume_up", "mute", false)
		s.slider(Rect{w - 198, b.Y + 34, 70, 18}, v.Volume)
	}
	s.playerEnd = len(s.Items)
}

func deckControls(s *Scene, v View, cx, y int) {
	for i, a := range []struct {
		icon, action string
		active       bool
	}{
		{"shuffle", "shuffle", v.Shuffle}, {"skip_previous", "previous", false},
		{playIcon(v), "toggle", true}, {"skip_next", "next", false}, {"repeat", "repeat", v.Repeat},
	} {
		b := Rect{cx - 84 + i*34, y, 32, 36}
		if i == 2 {
			s.control(b, "", a.icon, a.action, true)
		} else {
			s.icon(b, a.icon, a.action, a.active)
		}
	}
}

func compactDeck(s *Scene, v View, w, h int) {
	s.plate(Rect{0, 0, w, h}, "surface", 12)
	s.add(Element{Kind: "art", Box: Rect{12, 12, 56, 56}, Text: v.Current.ID, background: "surface3", radius: 9})
	s.text(Rect{80, 12, w - 126, 28}, domain.TrackSearchTitle(v.Current.Title), "text", 16, true, false)
	s.text(Rect{80, 40, w - 126, 22}, v.Current.Artist, "muted", 13, false, false)
	s.add(Element{Kind: "target", Box: Rect{8, 8, w - 48, 62}, Action: "full"})
	s.icon(Rect{w - 36, 10, 28, 30}, "close", "close-mini", false)
	s.icon(Rect{w/2 - 60, 72, 32, 32}, "skip_previous", "previous", false)
	s.control(Rect{w/2 - 18, 70, 36, 36}, "", playIcon(v), "toggle", true)
	s.icon(Rect{w/2 + 28, 72, 32, 32}, "skip_next", "next", false)
	count := min(6, len(v.QuickActions))
	for i, k := range v.QuickActions[:count] {
		a := map[string]struct{ icon, action string }{"like": {"favorite_border", "like-current"}, "queue": {"queue_music", "queue"},
			"open-app": {"open_in_full", "full"}, "settings": {"settings", "settings"}, "shuffle": {"shuffle", "shuffle"},
			"previous": {"skip_previous", "previous"}, "next": {"skip_next", "next"}}
		if item, ok := a[k]; ok {
			cell := (w - 24) / max(1, count)
			s.icon(Rect{12 + i*cell + (cell-28)/2, 108, 28, 28}, item.icon, item.action, false)
		}
	}
	s.seek(Rect{12, h - 30, w - 24, 20}, v)
}

func listeningRoom(s *Scene, v View, w, h int) {
	s.icon(Rect{16, 12, 40, 40}, "arrow_back", "back", false)
	s.text(Rect{0, 12, w, 40}, tr(v, "now"), "muted", 15, true, true)
	s.icon(Rect{w - 84, 12, 36, 40}, DislikeIcon(v.Current.Disliked), "dislike-current", v.Current.Disliked)
	s.icon(Rect{w - 44, 12, 36, 40}, likeIcon(v.Current.Liked), "like-current", v.Current.Liked)
	if !v.HasCurrent {
		return
	}
	if w < 820 || h < 490 {
		size := max(48, min(230, min(w-48, h-256)))
		y := max(56, (h-206-size)/2)
		s.add(Element{Kind: "art", Box: Rect{(w - size) / 2, y, size, size}, Text: v.Current.ID, background: "surface3", radius: 14})
		roomControls(s, v, Rect{24, y + size + 8, w - 48, max(1, h-y-size-16)})
		return
	}
	cover := min(440, min(h-112, w*42/100))
	details := min(460, w-cover-96)
	x := (w - cover - details - 48) / 2
	y := (h + 48 - cover) / 2
	s.add(Element{Kind: "art", Box: Rect{x, y, cover, cover}, Text: v.Current.ID, background: "surface3", radius: 16})
	roomControls(s, v, Rect{x + cover + 48, y, details, cover})
}

func roomControls(s *Scene, v View, r Rect) {
	title := domain.TrackSearchTitle(v.Current.Title)
	size := 26
	if r.H >= 300 {
		size = 36
	}
	lines := max(1, min(4, len(wrapText(title, r.W, size))))
	th := min(150, lines*(size+8))
	extra := 0
	if r.H >= 230 {
		extra = 40
	}
	content := extra + th + 28 + 42 + 46 + 24
	y := r.Y + max(0, (r.H-content)/2)
	if extra > 0 {
		s.add(Element{Kind: "wave", Box: Rect{r.X, y, r.W, 28}, Text: "player", color: "accent"})
		y += extra
	}
	s.add(Element{Kind: "text", Box: Rect{r.X, y, r.W, th}, Text: title, color: "text", size: size, bold: true, wrap: true, center: true})
	y += th
	names := domain.ArtistNames(v.Current)
	// Give each name room for the actual font metrics. A single artist
	// uses the entire row, including short names with wide glyphs.
	if len(names) == 1 {
		s.add(Element{Kind: "text", Box: Rect{r.X, y, r.W, 24}, Text: names[0], color: "muted", size: 15, center: true, Action: "artist:" + names[0]})
	} else {
		width := 0
		for _, name := range names {
			width += artistLabelWidth(name) + 8
		}
		x := r.X + max(0, (r.W-width)/2)
		for _, name := range names {
			w := min(artistLabelWidth(name), r.W)
			if x+w > r.X+r.W && x > r.X {
				x, y = r.X, y+24
			}
			s.add(Element{Kind: "text", Box: Rect{x, y, w, 24}, Text: name, color: "muted", size: 15, center: true, Action: "artist:" + name})
			x += w + 8
		}
	}
	y += 30
	if !v.lyricsOpen && y+36+70 <= r.Y+r.H {
		lx := r.X + (r.W-150)/2
		s.control(Rect{lx, y, 150, 30}, tr(v, "lyrics"), "lyrics", "lyrics", false)
		y += 36
	}
	cx := r.X + r.W/2
	s.icon(Rect{cx - 70, y, 34, 36}, "skip_previous", "previous", false)
	s.control(Rect{cx - 20, y - 2, 40, 40}, "", playIcon(v), "toggle", true)
	s.icon(Rect{cx + 36, y, 34, 36}, "skip_next", "next", false)
	y += 46
	s.seek(Rect{r.X, y, r.W, 20}, v)
}
