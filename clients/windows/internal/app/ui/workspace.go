package ui

import (
	"fmt"
	"slices"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func workspacePage(s *Scene, v View, area Rect) int {
	titles := map[string]string{
		"home": "homeTitle", "search": "searchTitle", "wave": "wave", "liked": "liked",
		"library": "library", "settings": "settings", "queue": "queue", "profile": "profile",
		"artist": "artist", "outputs": "outputs", "themes": "theme", "languages": "language",
		"quick-actions": "quickActions", "statistics": "statistics", "why": "why",
		"changelog": "changelog", "updates": "updates",
	}
	title := tr(v, titles[v.Page])
	if v.Page == "artist" {
		title = v.Artist
	}
	if title == "" {
		title = tr(v, "homeTitle")
	}
	x, y, w := area.X, area.Y, area.W
	back := slices.Contains([]string{"settings", "queue", "profile", "artist", "outputs", "themes", "languages", "quick-actions", "statistics", "why", "changelog", "updates"}, v.Page)
	if back {
		s.flatButton(Rect{x, y + 4, 36, 36}, "arrow_back", "back", false)
		x += 48
	}
	size := 34
	if w < 600 {
		size = 27
	}
	header := 46
	compact := area.H < 380
	if compact {
		size, header = 24, 34
	}
	s.label(Rect{x, y, max(1, area.X+area.W-x), header}, title, "text", size, true, false)
	y += header + 2
	sub := map[string]string{"home": "homeSub", "search": "searchSub", "wave": "forYouSub"}[v.Page]
	if sub != "" && !compact {
		line := tr(v, sub)
		if v.Page == "search" && v.Searching {
			line += " · " + tr(v, "searching")
		}
		if v.Page == "search" && len(v.Tracks) > 0 {
			line += " · " + fmt.Sprintf(tr(v, "trackCount"), len(v.Tracks))
		}
		s.label(Rect{area.X, y, w, 24}, line, "muted", 15, false, false)
		y += 30
	}
	if compact {
		y += 4
	} else {
		y += 12
	}
	if v.Notice != "" && slices.Contains([]string{"settings", "themes", "languages", "quick-actions", "outputs", "updates"}, v.Page) {
		s.label(Rect{area.X, y, w, 24}, v.Notice, "muted", 14, false, false)
		y += 28
	}
	content := Rect{area.X, y, w, 0}
	switch v.Page {
	case "settings", "themes", "languages", "quick-actions", "outputs", "updates":
		return settingsWorkspace(s, v, content)
	case "profile":
		return addProfilePage(s, v, content)
	case "statistics", "why", "changelog":
		for _, line := range v.InfoLines {
			rows, _ := wrapLyrics([]lyrictext.Line{{Text: line}}, w-32, 15)
			h := max(44, len(rows)*21+16)
			s.panel(Rect{area.X, y, w, h}, "surface", 10)
			s.add(Element{Kind: "text", Box: Rect{area.X + 16, y + 8, w - 32, h - 16}, Text: line, color: "text", size: 15, wrap: true})
			y += h + 8
		}
		return y
	case "home":
		if compact {
			waveWidth := min(142, w/3)
			buttonX := area.X + waveWidth + 32
			s.panel(Rect{area.X, y, w, 62}, "hero", 10)
			s.label(Rect{area.X + 12, y + 4, waveWidth, 24}, tr(v, "wave"), "accent", 14, true, false)
			s.add(Element{Kind: "wave", Box: Rect{area.X + 12, y + 30, waveWidth, 22}, color: "accent"})
			s.button(Rect{buttonX, y + 14, min(235, max(1, area.X+w-buttonX-12)), 34}, tr(v, "playWave"), "play_arrow", "play-wave", true)
			y += 70
			s.label(Rect{area.X, y, w / 2, 28}, tr(v, "forYou"), "text", 18, true, false)
			s.button(Rect{area.X + w - min(230, w/2), y, min(230, w/2), 28}, tr(v, "playUnknown"), "explore", "play-unknown", false)
			y += 34
		} else {
			y = waveFeature(s, v, content)
			s.button(Rect{area.X, y, min(240, w), 36}, tr(v, "playUnknown"), "explore", "play-unknown", false)
			y += 52
			s.label(Rect{area.X, y, w, 30}, tr(v, "forYou"), "text", 21, true, false)
			y += 38
		}
	case "wave":
		s.button(Rect{area.X, y, min(200, w), 36}, tr(v, "playWave"), "play_arrow", "play-wave", true)
		y += 48
	case "artist":
		y = artistWorkspace(s, v, Rect{area.X, y, w, 0}, compact)
	case "library":
		s.button(Rect{area.X, y, min(210, w), 36}, tr(v, "folder"), "create_new_folder", "folder", false)
		y += 48
	}
	busy := v.Searching && v.Page == "search" || v.ArtistLoading && v.Page == "artist" ||
		v.Ranking && (v.Page == "home" || v.Page == "wave") || v.Scanning
	if v.Notice != "" {
		rows, _ := wrapLyrics([]lyrictext.Line{{Text: v.Notice}}, w, 14)
		h := max(26, len(rows)*20)
		s.add(Element{Kind: "text", Box: Rect{area.X, y, w, h}, Text: v.Notice, color: "muted", size: 14, wrap: true})
		y += h + 8
	}
	if busy && len(v.Tracks) == 0 {
		s.label(Rect{area.X, y, w, 30}, tr(v, "loading"), "muted", 15, false, false)
		y += 36
	} else if len(v.Tracks) == 0 {
		s.label(Rect{area.X, y, w, 36}, tr(v, "empty"), "muted", 16, false, false)
		y += 42
	}
	return trackRows(s, v, Rect{area.X, y, w, 0})
}

func waveFeature(s *Scene, v View, r Rect) int {
	h := 174
	if r.W < 600 {
		h = 156
	}
	s.panel(Rect{r.X, r.Y, r.W, h}, "hero", 16)
	s.panel(Rect{r.X, r.Y + 16, 3, h - 32}, "accent", 2)
	left := min(390, max(180, r.W*48/100))
	s.label(Rect{r.X + 20, r.Y + 14, left - 24, 24}, tr(v, "wave"), "accent", 14, true, false)
	s.add(Element{Kind: "text", Box: Rect{r.X + 20, r.Y + 40, left - 24, 52}, Text: tr(v, "waveTitle"), color: "text", size: 20, bold: true, wrap: true})
	s.button(Rect{r.X + 20, r.Y + h - 46, min(200, left-24), 32}, tr(v, "playWave"), "play_arrow", "play-wave", true)
	if r.W-left > 40 {
		s.add(Element{Kind: "wave", Box: Rect{r.X + left + 12, r.Y + 30, r.W - left - 32, h - 60}, color: "accent"})
	}
	return r.Y + h + 14
}

func trackRows(s *Scene, v View, r Rect) int {
	const step, height = 68, 60
	// Only materialize rows close to the visible page.
	first := max(0, (s.ScrollArea.Y-r.Y+v.Scroll)/step-1)
	if s.ScrollArea.H == 0 {
		first = max(0, (v.Scroll-r.Y+76)/step-1)
	}
	last := min(len(v.Tracks), max(first, (v.Scroll+s.Height-r.Y)/step+1))
	for i := first; i < last; i++ {
		t := v.Tracks[i]
		b := Rect{r.X, r.Y + i*step, r.W, height}
		s.add(Element{Kind: "row", Box: b, background: "surface", radius: 10, Action: "play:" + t.ID, Text: map[bool]string{true: "current"}[v.HasCurrent && t.ID == v.Current.ID]})
		s.add(Element{Kind: "art", Box: Rect{b.X + 8, b.Y + 6, 48, 48}, Text: t.ID, background: "surface3", radius: 8})
		n := 4
		if v.Page == "wave" {
			n++
		}
		controls := min(n*34, max(100, b.W/3))
		cell := max(20, controls/n)
		textW := max(1, b.W-76-controls-8)
		s.label(Rect{b.X + 68, b.Y + 5, textW, 26}, domain.TrackSearchTitle(t.Title), "text", 16, true, false)
		addArtistLinks(s, t, Rect{b.X + 68, b.Y + 31, textW, 22}, 13)
		x := b.X + b.W - controls - 4
		s.flatButton(Rect{x, b.Y + 12, cell, 36}, "lyrics", "lyrics-for:"+t.ID, false)
		s.flatButton(Rect{x + cell, b.Y + 12, cell, 36}, likeIcon(t.Liked), "like:"+t.ID, t.Liked)
		s.flatButton(Rect{x + 2*cell, b.Y + 12, cell, 36}, DislikeIcon(t.Disliked), "dislike:"+t.ID, t.Disliked)
		icon := "play_arrow"
		if t.Path == "" && t.StreamURL == "" {
			icon = "open_in_new"
		}
		s.flatButton(Rect{x + 3*cell, b.Y + 12, cell, 36}, icon, "play:"+t.ID, true)
		if n == 5 {
			s.flatButton(Rect{x + 4*cell, b.Y + 12, cell, 36}, "info_outline", "why:"+t.ID, false)
		}
	}
	return r.Y + len(v.Tracks)*step
}

func artistWorkspace(s *Scene, v View, r Rect, compact bool) int {
	summary := v.ArtistSummary
	lines, _ := wrapLyrics([]lyrictext.Line{{Text: summary}}, max(1, r.W-124), 15)
	h := max(100, len(lines)*21+48)
	if compact {
		h = 64
	}
	s.panel(Rect{r.X, r.Y, r.W, h}, "surface", 12)
	art := 72
	if compact {
		art = 44
	}
	s.add(Element{Kind: "art", Box: Rect{r.X + 12, r.Y + 10, art, art}, Text: "artist:" + v.Artist, background: "surface3", radius: 10})
	tx := r.X + art + 28
	tw := max(1, r.X+r.W-tx-12)
	s.add(Element{Kind: "text", Box: Rect{tx, r.Y + 8, tw, h - 40}, Text: summary, color: "muted", size: 15, wrap: true})
	if v.ArtistURL != "" {
		s.button(Rect{tx, r.Y + h - 30, min(180, tw), 24}, tr(v, "openWiki"), "open_in_new", "artist-link", false)
	}
	y := r.Y + h + 12
	bw := min(140, max(50, (r.W-16)/3))
	like, dislike := "likeArtist", "dislikeArtist"
	if v.ArtistRating == 1 {
		like = "unlikeArtist"
	}
	if v.ArtistRating == -1 {
		dislike = "undoDislikeArtist"
	}
	s.button(Rect{r.X, y, bw, 34}, tr(v, like), "thumb_up", "artist-like", v.ArtistRating == 1)
	s.button(Rect{r.X + bw + 8, y, bw, 34}, tr(v, dislike), "thumb_down", "artist-dislike", v.ArtistRating == -1)
	if compact && len(v.Tracks) > 0 {
		s.button(Rect{r.X + 2*bw + 16, y, bw, 34}, tr(v, "playAll"), "play_arrow", "play-artist", true)
		return y + 44
	}
	y += 44
	if len(v.Tracks) > 0 {
		s.button(Rect{r.X, y, 140, 34}, tr(v, "playAll"), "play_arrow", "play-artist", true)
		y += 44
	}
	return y
}

func settingsWorkspace(s *Scene, v View, r Rect) int {
	y := r.Y
	type option struct {
		key, action, value string
		selected           bool
	}
	var options []option
	switch v.Page {
	case "settings":
		on := func(b bool) string {
			if b {
				return "on"
			}
			return "off"
		}
		options = []option{
			{"theme", "theme", v.Theme, false}, {"language", "language", v.Lang, false},
			{"outputs", "outputs", "change", false}, {"quickActions", "quick-actions", "change", false},
			{"recommend", "toggle-recommend", on(v.Recommend), v.Recommend},
			{"autoplay", "toggle-autoplay", on(v.Autoplay), v.Autoplay},
			{"animations", "cycle-animations", v.Animations, false},
			{"uiSounds", "toggle-ui-sounds", on(v.UISounds), v.UISounds},
			{"tray", "toggle-tray", on(v.Tray), v.Tray},
			{"updates", "page:updates", "open", false}, {"changelog", "page:changelog", "open", false},
		}
	case "themes":
		for _, key := range []string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"} {
			options = append(options, option{key, "choice:" + key, "", key == v.Theme})
		}
	case "languages":
		for _, key := range []string{"en", "ru"} {
			options = append(options, option{key, "choice:" + key, "", key == v.Lang})
		}
	case "quick-actions":
		for _, key := range []string{"like", "queue", "open-app", "settings", "shuffle"} {
			options = append(options, option{key, "quick:" + key, "", slices.Contains(v.QuickActions, key)})
		}
	case "outputs":
		if v.OutputStatus != "" {
			s.label(Rect{r.X, y, r.W, 28}, v.OutputStatus, "muted", 14, false, false)
			y += 36
		}
		options = append(options, option{tr(v, "systemOutput"), "output-select:", "", v.SelectedOutput == ""})
		for _, d := range v.Outputs {
			options = append(options, option{d.Name, "output-select:" + d.ID, "", d.ID == v.SelectedOutput})
		}
	case "updates":
		s.label(Rect{r.X, y, r.W, 28}, tr(v, "version")+" "+v.AppVersion, "text", 17, true, false)
		s.label(Rect{r.X, y + 30, r.W, 28}, v.UpdateStatus, "muted", 14, false, false)
		y += 64
		s.button(Rect{r.X, y, 145, 36}, tr(v, "checkUpdates"), "refresh", "check-updates", false)
		if v.UpdateAvailable && !v.UpdateBusy {
			action, key := "open-release", "openRelease"
			if v.UpdateInstallable {
				action, key = "install-update", "installUpdate"
			}
			s.button(Rect{r.X + 153, y, min(190, max(1, r.W-153)), 36}, tr(v, key), "download", action, true)
		}
		return y + 44
	}
	for _, o := range options {
		b := Rect{r.X, y, r.W, 48}
		s.panel(b, "surface", 8)
		if o.selected {
			s.panel(Rect{b.X, b.Y + 8, 3, 32}, "accent", 2)
		}
		name := tr(v, o.key)
		if v.Page == "outputs" && o.key != tr(v, "systemOutput") || name == o.key {
			name = o.key
		}
		s.label(Rect{b.X + 14, b.Y, max(1, b.W-142), b.H}, name, "text", 15, false, false)
		if o.value != "" {
			s.label(Rect{b.X + b.W - 118, b.Y, 104, b.H}, tr(v, o.value), "muted", 13, false, true)
		}
		s.add(Element{Kind: "target", Box: b, Action: o.action})
		y += 54
	}
	if v.Page == "outputs" {
		s.button(Rect{r.X, y, 120, 34}, tr(v, "refresh"), "refresh", "output-refresh", false)
		y += 42
	}
	if v.Page == "settings" {
		s.label(Rect{r.X, y, r.W, 26}, tr(v, "volume"), "muted", 14, false, false)
		addSlider(s, Rect{r.X, y + 28, min(300, r.W), 20}, v.Volume, "volume")
		y += 58
	}
	return y
}
