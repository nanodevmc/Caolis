package ui

import (
	"github.com/nanodevmc/caolis/internal/domain"
)

func persistentTransport(s *Scene, v View, w, h, height int) {
	r := Rect{0, h - height, w, height}
	s.playerBounds, s.playerStart = r, len(s.Items)
	s.panel(r, "surface2", 0)
	s.panel(Rect{0, r.Y, w, 1}, "surface3", 0)
	art := 56
	s.add(Element{Kind: "art", Box: Rect{16, r.Y + 16, art, art}, Text: v.Current.ID, background: "surface3", radius: 8})
	left := min(280, max(140, w/4))
	s.label(Rect{84, r.Y + 14, left - 78, 28}, domain.TrackSearchTitle(v.Current.Title), "text", 16, true, false)
	artist := v.Current.Artist
	if v.Loading {
		artist = tr(v, "loading")
	}
	s.label(Rect{84, r.Y + 42, left - 78, 24}, artist, "muted", 13, false, false)
	s.add(Element{Kind: "target", Box: Rect{12, r.Y + 10, left - 12, 66}, Action: "full"})
	right := 158
	cx := (left + w - right) / 2
	if w < 900 {
		right = 112
		cx = (left + w - right) / 2
	}
	controls := []struct {
		icon, action string
		active       bool
	}{
		{"shuffle", "shuffle", v.Shuffle}, {"skip_previous", "previous", false},
		{playIcon(v.Playing, v.Loading), "toggle", true}, {"skip_next", "next", false}, {"repeat", "repeat", v.Repeat},
	}
	step := 36
	if w < 820 {
		step = 30
	}
	for i, a := range controls {
		box := Rect{cx - 2*step - 16 + i*step, r.Y + 6, min(32, step-2), 34}
		if i == 2 {
			s.button(box, "", a.icon, a.action, true)
		} else {
			s.flatButton(box, a.icon, a.action, a.active)
		}
	}
	seekW := min(360, max(80, w-left-right-24))
	addTimedSeek(s, v, Rect{cx - seekW/2, r.Y + 48, seekW, 20})
	for i, a := range []struct{ icon, action string }{{"lyrics", "toggle-lyrics"}, {"queue_music", "queue"}, {"picture_in_picture_alt", "mini"}} {
		s.flatButton(Rect{w - 116 + i*36, r.Y + 14, 32, 36}, a.icon, a.action, a.action == "toggle-lyrics" && v.lyricsOpen)
	}
	// Volume is intentionally on its own row at compact window widths.
	if w >= 960 {
		s.flatButton(Rect{w - 238, r.Y + 14, 32, 36}, "volume_up", "mute", false)
		addSlider(s, Rect{w - 198, r.Y + 23, 72, 18}, v.Volume, "volume")
	}
	s.playerEnd = len(s.Items)
}

func miniTransport(s *Scene, v View, w, h int) {
	s.panel(Rect{0, 0, w, h}, "surface", 12)
	s.add(Element{Kind: "art", Box: Rect{12, 12, 60, 60}, Text: v.Current.ID, background: "surface3", radius: 10})
	s.label(Rect{84, 12, w - 126, 28}, domain.TrackSearchTitle(v.Current.Title), "text", 16, true, false)
	s.label(Rect{84, 40, w - 126, 24}, v.Current.Artist, "muted", 13, false, false)
	s.add(Element{Kind: "target", Box: Rect{10, 8, w - 56, 64}, Action: "full"})
	s.flatButton(Rect{w - 38, 10, 30, 30}, "close", "close-mini", false)
	controls := []struct{ icon, action string }{{"skip_previous", "previous"}, {playIcon(v.Playing, v.Loading), "toggle"}, {"skip_next", "next"}}
	quick := map[string]struct{ icon, action string }{
		"like": {"favorite_border", "like-current"}, "queue": {"queue_music", "queue"},
		"open-app": {"open_in_full", "full"}, "settings": {"settings", "settings"}, "shuffle": {"shuffle", "shuffle"},
		"previous": {"skip_previous", "previous"}, "next": {"skip_next", "next"},
	}
	for _, key := range v.QuickActions {
		if a, ok := quick[key]; ok {
			controls = append(controls, a)
		}
	}
	cell := max(20, (w-20)/len(controls))
	for i, a := range controls {
		b := Rect{10 + i*cell + (cell-28)/2, 80, min(28, cell), 32}
		if a.action == "toggle" {
			s.button(b, "", a.icon, a.action, true)
		} else {
			s.flatButton(b, a.icon, a.action, false)
		}
	}
	addTimedSeek(s, v, Rect{12, h - 30, w - 24, 20})
}

func fullWorkspace(s *Scene, v View, w, h int) {
	s.add(Element{Kind: "ambient", Box: Rect{w/2 + 88, 24, 64, 16}, color: "accent"})
	s.flatButton(Rect{16, 12, 40, 40}, "arrow_back", "back", false)
	s.label(Rect{64, 12, w - 128, 40}, tr(v, "now"), "muted", 15, true, true)
	s.flatButton(Rect{w - 84, 12, 36, 40}, DislikeIcon(v.Current.Disliked), "dislike-current", v.Current.Disliked)
	s.flatButton(Rect{w - 44, 12, 36, 40}, likeIcon(v.Current.Liked), "like-current", v.Current.Liked)
	if !v.HasCurrent {
		return
	}
	if w < 760 || h < 480 {
		art := max(48, min(240, min(w-48, h-250)))
		y := max(58, (h-230-art)/2)
		s.add(Element{Kind: "art", Box: Rect{(w - art) / 2, y, art, art}, Text: v.Current.ID, background: "surface2", radius: 14})
		playerDetails(s, v, Rect{24, y + art + 8, w - 48, max(1, h-y-art-16)})
		return
	}
	gap := 40
	art := min(420, min((w-gap-80)/2, h-120))
	right := min(440, w-art-gap-72)
	x := (w - art - gap - right) / 2
	y := (h + 48 - art) / 2
	s.add(Element{Kind: "art", Box: Rect{x, y, art, art}, Text: v.Current.ID, background: "surface2", radius: 16})
	playerDetails(s, v, Rect{x + art + gap, y, right, art})
}

func playerDetails(s *Scene, v View, r Rect) {
	y := r.Y
	size := 28
	if r.W >= 320 && r.H >= 300 {
		size = 36
	}
	title := domain.TrackSearchTitle(v.Current.Title)
	th := min(90, max(34, titleLineCount(title, r.W, size)*(size*14/10)+4))
	if r.H < 200 {
		th = 32
		size = 20
	}
	if r.H >= 300 {
		contentHeight := 42 + th + 28 + 48 + 20
		if !v.lyricsOpen && contentHeight+38 <= r.H {
			contentHeight += 38
		}
		y += max(0, (r.H-contentHeight)/2)
	}
	if r.H >= 230 {
		s.add(Element{Kind: "wave", Box: Rect{r.X, y, r.W, 32}, Text: "player", color: "accent"})
		y += 42
	}
	s.add(Element{Kind: "text", Box: Rect{r.X, y, r.W, th}, Text: title, color: "text", size: size, bold: true, wrap: th > 34})
	y += th
	addArtistLinks(s, v.Current, Rect{r.X, y, r.W, 24}, 15)
	y += 28
	if !v.lyricsOpen && y+34+78 <= r.Y+r.H {
		s.button(Rect{r.X, y, 132, 30}, tr(v, "lyrics"), "lyrics", "lyrics", false)
		y += 38
	}
	cx := r.X + r.W/2
	s.flatButton(Rect{cx - 78, y + 4, 34, 36}, "skip_previous", "previous", false)
	s.button(Rect{cx - 20, y, 40, 40}, "", playIcon(v.Playing, v.Loading), "toggle", true)
	s.flatButton(Rect{cx + 44, y + 4, 34, 36}, "skip_next", "next", false)
	y += 48
	addTimedSeek(s, v, Rect{r.X, y, r.W, 20})
}
