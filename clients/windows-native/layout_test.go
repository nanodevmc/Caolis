package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/lyrics"
)

func TestInteractiveTargetsAtCommonSizes(t *testing.T) {
	track := domain.Track{ID: "track:1", Title: "A long title", Artist: "Artist", Path: "music.mp3"}
	for _, size := range [][2]int{{800, 560}, {1024, 640}, {1200, 720}, {1366, 768}, {1920, 1080}} {
		for _, page := range []string{"home", "search", "wave", "liked", "library", "settings", "outputs", "profile", "artist", "queue", "full", "lyrics", "qr", "intro"} {
			v := view{page: page, lang: "ru", theme: "dark-lime", tracks: []domain.Track{track}, current: track, hasCurrent: true, duration: 200, position: 30, lyricLines: []lyricLine{{at: 0, text: "line"}}, overlayPage: "full", outputs: []outputDevice{{ID: "headset", Name: "Headset"}}}
			s := buildScene(v, size[0], size[1])
			for _, e := range s.items {
				if e.action == "" {
					continue
				}
				b := e.box
				if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
					t.Errorf("%s %v: %s outside: %+v", page, size, e.action, b)
					continue
				}
				x, y := b.X+b.W/2, b.Y+b.H/2
				if action, _ := s.hit(x, y); action != e.action {
					t.Errorf("%s %v: %s covered by %s", page, size, e.action, action)
				}
			}
		}
	}
}

func TestLyricsModalBlocksBackground(t *testing.T) {
	s := buildScene(view{page: "lyrics", overlayPage: "full", lang: "en", hasCurrent: true}, 1200, 720)
	if action, _ := s.hit(45, 44); action != "" {
		t.Fatalf("background action %q", action)
	}
	var close, edit bool
	for _, e := range s.items {
		close = close || e.action == "back"
		edit = edit || e.action == "edit-lyrics"
	}
	if !close || !edit || s.search.W != 0 {
		t.Fatal("missing modal controls")
	}
}

func TestLyricsPreservesUnderlyingTrackList(t *testing.T) {
	m := model{page: "lyrics", tracks: []domain.Track{{ID: "search-result"}}}
	m.refreshTracks()
	if len(m.tracks) != 1 || m.tracks[0].ID != "search-result" {
		t.Fatal("lyrics replaced the underlying page")
	}
}

func TestSearchShowsTotalTrackCount(t *testing.T) {
	s := buildScene(view{page: "search", lang: "ru", query: "Artist", tracks: make([]domain.Track, 31)}, 1200, 720)
	for _, e := range s.items {
		if e.kind == "text" && strings.Contains(e.text, "Треков: 31") {
			return
		}
	}
	t.Fatal("search result count is missing")
}

func TestLongTitleKeepsPlayerControlsOnScreen(t *testing.T) {
	v := view{page: "full", lang: "ru", hasCurrent: true, current: domain.Track{Title: strings.Repeat("Очень длинное название ", 40)}}
	for _, size := range [][2]int{{800, 560}, {1024, 640}, {1200, 720}} {
		for _, e := range buildScene(v, size[0], size[1]).items {
			if e.action != "" && (e.box.Y < 0 || e.box.Y+e.box.H > size[1]) {
				t.Errorf("%v: %s outside screen: %+v", size, e.action, e.box)
			}
		}
	}
}

func TestTrackListsRemainUsableAtMinimumSize(t *testing.T) {
	tracks := make([]domain.Track, 20)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: "Track", Artist: "Artist", Path: "track.mp3"}
	}
	for _, page := range []string{"home", "wave", "search", "artist", "liked", "library", "queue"} {
		for _, current := range []bool{false, true} {
			v := view{page: page, lang: "ru", tracks: tracks, hasCurrent: current, current: tracks[0]}
			s := buildScene(v, 800, 560)
			first, last := false, false
			for _, e := range s.items {
				first = first || e.action == "play:0"
			}
			v.scroll = s.maxScroll
			for _, e := range buildScene(v, 800, 560).items {
				last = last || e.action == "play:19"
			}
			if !first || !last {
				t.Errorf("%s current=%v: first=%v last=%v", page, current, first, last)
			}
		}
	}
}

func TestBottomSeekDoesNotOverlapOtherControls(t *testing.T) {
	for _, width := range []int{800, 900, 1024, 1200, 1920} {
		s := buildScene(view{page: "search", lang: "ru", hasCurrent: true}, width, 640)
		var seek rect
		for _, e := range s.items {
			if e.action == "seek" {
				seek = e.box
			}
		}
		for _, e := range s.items {
			if e.action != "queue" && e.action != "mini" && e.action != "mute" && e.action != "volume" {
				continue
			}
			b := e.box
			if seek.X < b.X+b.W && b.X < seek.X+seek.W && seek.Y < b.Y+b.H && b.Y < seek.Y+seek.H {
				t.Errorf("width %d: seek overlaps %s", width, e.action)
			}
		}
	}
}

func TestSceneElementsStayInsideWindow(t *testing.T) {
	track := domain.Track{ID: "track", Title: strings.Repeat("Длинное название ", 20), Artist: "Artist", Path: "track.mp3"}
	for _, size := range [][2]int{{800, 560}, {1024, 640}, {1366, 768}, {1920, 1080}} {
		for _, lang := range []string{"ru", "en"} {
			for _, page := range []string{"home", "wave", "search", "artist", "liked", "library", "queue", "settings", "themes", "languages", "quick-actions", "outputs", "profile", "full", "lyrics", "qr", "intro"} {
				v := view{page: page, lang: lang, current: track, tracks: []domain.Track{track}, hasCurrent: true, overlayPage: "search", lyricLines: []lyricLine{{text: "Lyrics"}}, artistURL: "https://example.com"}
				for _, e := range buildScene(v, size[0], size[1]).items {
					b := e.box
					if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
						t.Errorf("%s %s %v: %s %q outside: %+v", page, lang, size, e.kind, e.action, b)
					}
				}
			}
		}
	}
}

func TestScrollIndicatorTracksPosition(t *testing.T) {
	area := rect{100, 20, 4, 200}
	var top, bottom scene
	addScrollIndicator(&top, area, 0, 30, 5)
	addScrollIndicator(&bottom, area, 30, 30, 5)
	if len(top.items) != 2 || len(bottom.items) != 2 || top.items[1].box.Y != area.Y || bottom.items[1].box.Y+bottom.items[1].box.H != area.Y+area.H {
		t.Fatal("scroll indicator does not reach both ends")
	}
}

func TestHomeActionsStayWithinHero(t *testing.T) {
	for _, width := range []int{800, 900, 1024, 1200} {
		for height := 560; height <= 900; height += 10 {
			s := buildScene(view{page: "home", lang: "ru", hasCurrent: true}, width, height)
			var hero rect
			for _, e := range s.items {
				if e.kind == "panel" && e.background == "hero" {
					hero = e.box
				}
			}
			for _, e := range s.items {
				if e.action == "play-wave" || (e.action == "full" && e.kind == "button") {
					b := e.box
					if b.X < hero.X || b.Y < hero.Y || b.X+b.W > hero.X+hero.W || b.Y+b.H > hero.Y+hero.H {
						t.Errorf("%dx%d: %s outside hero", width, height, e.action)
					}
				}
			}
		}
	}
}

func TestTitleAndOutputSelection(t *testing.T) {
	if n := titleLineCount("A", 440, 42); n != 1 {
		t.Fatalf("short title %d", n)
	}
	if n := titleLineCount("A much longer title for the player", 200, 42); n < 2 {
		t.Fatalf("long title %d", n)
	}
	devices := []outputDevice{{ID: "headset", Name: "Headset"}}
	if availableOutput("headset", devices) != "headset" || availableOutput("offline", devices) != "" {
		t.Fatal("device fallback")
	}
}

func TestSeekGeometry(t *testing.T) {
	var s scene
	addSlider(&s, rect{100, 20, 200, 20}, 0.5, "seek")
	for _, x := range []int{100, 150, 299} {
		if a, b := s.hit(x, 30); a != "seek" || b.X != 100 || b.W != 200 {
			t.Fatalf("bad hit %d: %s %+v", x, a, b)
		}
	}
	if a, _ := s.hit(300, 30); a != "" {
		t.Fatal("right edge should be exclusive")
	}
}

func TestLyricsParsing(t *testing.T) {
	lines := lyricLines(&lyrics.Record{SyncedLyrics: "[01:02.30][00:03.5] hello\n[00:04.007] world"})
	if len(lines) != 3 || math.Abs(lines[0].at-3.5) > 1e-8 || math.Abs(lines[1].at-4.007) > 1e-8 || lines[2].text != "hello" {
		t.Fatalf("%+v", lines)
	}
	plain := lyricLines(&lyrics.Record{PlainLyrics: "one\ntwo"})
	if len(plain) != 2 || plain[0].at != -1 {
		t.Fatalf("%+v", plain)
	}
}

func TestLocalSearchAndTranslations(t *testing.T) {
	x := domain.Track{Title: "Династия", Artist: "VILLIAN", Album: "Зло"}
	for _, q := range []string{"династия", "  villian  ", "ЗЛО"} {
		if !matches(x, q) {
			t.Errorf("missing %q", q)
		}
	}
	if matches(x, "other") {
		t.Fatal("unexpected match")
	}
	for key, values := range words {
		if values[0] == "" || values[1] == "" {
			t.Errorf("missing translation %s", key)
		}
	}
	if tr("wave", "ru") != "Моя волна" || clockText(65.9) != "1:05" {
		t.Fatal("formatting")
	}
}

func TestSettingsAndMiniControls(t *testing.T) {
	for _, page := range []string{"themes", "languages", "quick-actions", "profile", "settings"} {
		s := buildScene(view{page: page, lang: "ru", theme: "dark-lime", hasCurrent: true}, 1200, 720)
		found := false
		for _, e := range s.items {
			if e.action == "toggle" {
				found = true
			}
			if page == "profile" && e.action == "export" {
				t.Fatal("export must require a profile")
			}
		}
		if !found {
			t.Errorf("%s: missing player", page)
		}
	}
	for _, w := range []int{300, 340, 400} {
		s := buildScene(view{page: "mini", hasCurrent: true, quickActions: []string{"like", "queue", "open-app", "settings", "shuffle"}}, w, 184)
		for _, e := range s.items {
			if e.action == "" {
				continue
			}
			b := e.box
			if b.X < 0 || b.Y < 0 || b.X+b.W > w || b.Y+b.H > 184 {
				t.Errorf("%d: %s outside %+v", w, e.action, b)
				continue
			}
			if a, _ := s.hit(b.X+b.W/2, b.Y+b.H/2); a != e.action {
				t.Errorf("%d: %s covered by %s", w, e.action, a)
			}
		}
	}
}

func TestImportedCountsAndArtistMatching(t *testing.T) {
	got := mergeCounts(map[string]int{" Rock ": 2, "": 9}, map[string]int{"rock": 3, "Jazz": 1})
	if got["rock"] != 5 || got["jazz"] != 1 || len(got) != 2 {
		t.Fatalf("%v", got)
	}
	if stats := languageStats(map[string]int{"ru": 2, "en": 1}); len(stats) != 2 || stats[0] != "ru · 2" {
		t.Fatalf("%v", stats)
	}
	track := domain.Track{Artist: "One", Artists: []string{"One", "Two"}}
	if !artistMatches(track, "two") || artistMatches(track, "Three") {
		t.Fatal("artist matching")
	}
}

func TestSearchRelevance(t *testing.T) {
	track := domain.Track{Title: "Династия", Artist: "VILLIAN / madk1d"}
	for _, q := range []string{"madk1d", "Династия VILLIAN", "VILLIAN династия"} {
		if searchRelevance(track, q) == 0 {
			t.Errorf("missing %q", q)
		}
	}
	if searchRelevance(track, "unrelated") != 0 {
		t.Fatal("unrelated result")
	}
	exact := domain.Track{Title: "Song", Artist: "madk1d"}
	if searchRelevance(exact, "madk1d") <= searchRelevance(track, "madk1d") {
		t.Fatal("exact artist should rank first")
	}
}
