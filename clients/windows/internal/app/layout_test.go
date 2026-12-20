package app

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/tracksearch"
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
				if page == "lyrics" && (e.action == "lyrics-panel" || s.drawerBounds.has(e.box.X+e.box.W/2, e.box.Y+e.box.H/2) && e.action != "back" && e.action != "edit-lyrics") {
					continue
				}
				b := e.box
				if e.clip != (rect{}) {
					b = b.intersect(e.clip)
				}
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

func TestLyricsDrawerKeepsBackgroundInteractive(t *testing.T) {
	s := buildScene(view{page: "lyrics", overlayPage: "home", lang: "en", hasCurrent: true}, 1200, 720)
	if action, _ := s.hit(45, 138); action != "page:home" {
		t.Fatalf("background navigation: %q", action)
	}
	if action, _ := s.hit(s.drawerBounds.X+5, 400); action != "lyrics-panel" {
		t.Fatalf("drawer did not capture the click: %q", action)
	}
	var close, edit bool
	for _, e := range s.items {
		close = close || e.action == "back"
		edit = edit || e.action == "edit-lyrics"
	}
	if !close || !edit || s.search.W == 0 {
		t.Fatal("missing drawer controls")
	}
}

func TestTrackAnnotationsAreSeparatedInPlayerAndLists(t *testing.T) {
	track := domain.Track{ID: "song", Title: "Ты чё обиделась (hitmo.net)", Artist: "Madk1d", Path: "song.mp3"}
	for _, page := range []string{"home", "search", "full"} {
		v := view{page: page, lang: "ru", current: track, tracks: []domain.Track{track}, hasCurrent: true}
		found := false
		for _, e := range buildScene(v, 1200, 720).items {
			if e.text == track.Title {
				t.Errorf("%s exposes the source annotation in the title", page)
			}
			found = found || e.text == "Ты чё обиделась"
		}
		if !found {
			t.Errorf("%s is missing the clean title", page)
		}
	}
}

func TestNestedPagesExposeBackNavigation(t *testing.T) {
	for _, page := range []string{"themes", "languages", "quick-actions", "outputs", "artist", "profile", "queue"} {
		for _, size := range [][2]int{{800, 560}, {1024, 480}, {1200, 720}} {
			s := buildScene(view{page: page, lang: "ru", hasCurrent: true}, size[0], size[1])
			found := false
			for _, e := range s.items {
				if e.action == "back" {
					found = true
					x, y := e.box.X+e.box.W/2, e.box.Y+e.box.H/2
					if action, _ := s.hit(x, y); action != "back" {
						t.Errorf("%s %v: back is covered by %s", page, size, action)
					}
				}
			}
			if !found {
				t.Errorf("%s %v: missing back navigation", page, size)
			}
		}
	}
}

func TestArtistLinksInRowsAndFullPlayer(t *testing.T) {
	track := domain.Track{ID: "track", Title: "Song", Artist: "Artist One feat. Artist Two", Path: "track.mp3"}
	for _, page := range []string{"search", "full"} {
		s := buildScene(view{page: page, lang: "en", current: track, hasCurrent: true, tracks: []domain.Track{track}}, 1200, 720)
		for _, name := range []string{"Artist One", "Artist Two"} {
			found := false
			for _, e := range s.items {
				if e.action == "artist:"+name {
					found = true
					if a, _ := s.hit(e.box.X+e.box.W/2, e.box.Y+e.box.H/2); a != e.action {
						t.Errorf("%s: %s is covered by %s", page, name, a)
					}
				}
			}
			if !found {
				t.Errorf("%s: missing %s", page, name)
			}
		}
	}
}

func TestSettingsAndQRShowFeedback(t *testing.T) {
	for _, page := range []string{"settings", "themes", "languages", "quick-actions", "outputs", "qr"} {
		v := view{page: page, lang: "en", notice: "Feedback"}
		found := false
		for _, e := range buildScene(v, 1200, 440).items {
			if e.text == v.notice {
				found = true
				if e.box.Y+e.box.H > 440 {
					t.Errorf("%s: feedback outside window", page)
				}
			}
		}
		if !found {
			t.Errorf("%s: missing feedback", page)
		}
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
					if e.clip != (rect{}) {
						b = b.intersect(e.clip)
					}
					if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
						t.Errorf("%s %s %v: %s %q outside: %+v", page, lang, size, e.kind, e.action, b)
					}
				}
			}
		}
	}
}

func TestScenesAtMinimumAndIntermediateWindowSizes(t *testing.T) {
	tracks := make([]domain.Track, 24)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: strings.Repeat("Длинное название ", 6), Artist: "Artist One feat. Artist Two", Path: "track.mp3"}
	}
	for _, width := range []int{720, 760, 800, 900, 1024, 1200, 1366} {
		for _, height := range []int{440, 480, 520, 560, 640, 720} {
			for _, lang := range []string{"ru", "en"} {
				for _, page := range []string{"home", "wave", "search", "artist", "liked", "library", "queue", "settings", "themes", "languages", "quick-actions", "outputs", "profile", "full", "lyrics", "qr", "intro"} {
					for _, scroll := range []int{0, 3, 100} {
						v := view{page: page, lang: lang, current: tracks[0], tracks: tracks, hasCurrent: true, scroll: scroll, overlayPage: "search", overlayScroll: scroll, lyricLines: []lyricLine{{at: 0, text: "A line"}}, outputs: []outputDevice{{ID: "speaker", Name: "Speaker"}}}
						for _, e := range buildScene(v, width, height).items {
							b := e.box
							if e.clip != (rect{}) {
								b = b.intersect(e.clip)
							}
							if b.W < 0 || b.H < 0 || b.X < 0 || b.Y < 0 || b.X+b.W > width || b.Y+b.H > height {
								t.Fatalf("%s %s %dx%d scroll=%d: %s %q outside window: %+v", page, lang, width, height, scroll, e.kind, e.action, b)
							}
						}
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

func TestWrappedLyricsKeepTimestampGroups(t *testing.T) {
	lines := []lyricLine{{at: 0, text: "A short line"}, {at: 2, text: "A much longer line with several words and more words"}, {at: 4, text: ""}, {at: 6, text: strings.Repeat("Ж", 40)}}
	rows, starts := wrapLyrics(lines, 120, 16)
	if len(starts) != len(lines) || starts[0] != 0 || starts[2] <= starts[1]+1 || starts[3] <= starts[2] {
		t.Fatalf("invalid wrapped groups: rows=%+v starts=%v", rows, starts)
	}
	for i, row := range rows {
		if row.source < 0 || row.source >= len(lines) || i < starts[row.source] {
			t.Fatalf("invalid row %d: %+v", i, row)
		}
	}
	if rows[starts[2]].text != "" {
		t.Fatal("blank lyric line was lost")
	}
	v := view{page: "lyrics", lang: "en", lyricLines: lines, lyricFollows: true, position: 2.5}
	s := buildScene(v, 800, 560)
	active := 0
	for _, e := range s.items {
		if e.kind == "lyric-line" && lyricVisualStep(e, v.position) > 0 {
			active++
		}
	}
	if active < 1 {
		t.Fatal("active lyric is not highlighted")
	}
}

func BenchmarkLyricsScene(b *testing.B) {
	lines := make([]lyricLine, 500)
	for i := range lines {
		lines[i] = lyricLine{at: float64(i), text: "A moderately long line of synchronized lyrics for rendering"}
	}
	v := view{page: "lyrics", lang: "en", lyricLines: lines, lyricFollows: true, position: 200}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buildScene(v, 1200, 720)
	}
}

func TestLyricLayoutCacheInvalidatesOnResizeOrNewLyrics(t *testing.T) {
	lines := []lyricLine{{text: "one two three four five"}}
	var cache lyricLayoutCache
	cache.prepare(1, 200, lines)
	first := &cache.rows[0]
	cache.prepare(1, 200, lines)
	if first != &cache.rows[0] {
		t.Fatal("unchanged lyrics were wrapped again")
	}
	cache.prepare(1, 80, lines)
	if first == &cache.rows[0] || len(cache.rows) < 2 {
		t.Fatal("resize did not update wrapping")
	}
	cache.prepare(2, 80, []lyricLine{{text: "new"}})
	if cache.rows[0].text != "new" {
		t.Fatal("new lyrics reused stale rows")
	}
}

func BenchmarkCachedLyricsScene(b *testing.B) {
	lines := make([]lyricLine, 500)
	for i := range lines {
		lines[i] = lyricLine{at: float64(i), text: "A moderately long line of synchronized lyrics for rendering"}
	}
	var cache lyricLayoutCache
	cache.prepare(1, 508, lines)
	v := view{page: "lyrics", lang: "en", lyricLines: lines, lyricFollows: true, position: 200, lyricsWrapped: true, wrappedLyrics: cache.rows, lyricStarts: cache.starts}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buildScene(v, 1200, 720)
	}
}

func TestLocalSearchAndTranslations(t *testing.T) {
	x := domain.Track{Title: "Династия", Artist: "VILLIAN", Album: "Зло"}
	for _, q := range []string{"династия", "  villian  ", "ЗЛО"} {
		if !tracksearch.Matches(x, q) {
			t.Errorf("missing %q", q)
		}
	}
	if tracksearch.Matches(x, "other") {
		t.Fatal("unexpected match")
	}
	for key, values := range localize.Entries() {
		if values[0] == "" || values[1] == "" {
			t.Errorf("missing translation %s", key)
		}
	}
	if localize.Translate("wave", "ru") != "Моя волна" || clockText(65.9) != "1:05" {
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
	if stats := languageStats(map[string]int{"ru": 2, "Russian": 3, "en": 1}, "ru"); len(stats) != 2 || stats[0] != "Русский · 5" || stats[1] != "Английский · 1" {
		t.Fatalf("%v", stats)
	}
	track := domain.Track{Artist: "One", Artists: []string{"One", "Two"}}
	if !domain.ArtistMatches(track, "two") || domain.ArtistMatches(track, "Three") {
		t.Fatal("artist matching")
	}
}

func TestOutputStatusAndRetryRemainVisible(t *testing.T) {
	s := buildScene(view{page: "outputs", lang: "ru", outputStatus: localize.Translate("audioUnavailable", "ru")}, 720, 440)
	status, retry := false, false
	for _, e := range s.items {
		if e.kind == "text" && e.text == localize.Translate("audioUnavailable", "ru") {
			status = e.box.Y >= 0 && e.box.Y+e.box.H <= 440
		}
		if e.action == "output-refresh" {
			retry = e.box.Y >= 0 && e.box.Y+e.box.H <= 440
		}
	}
	if !status || !retry {
		t.Fatalf("output status visible=%v, retry visible=%v", status, retry)
	}
}

func TestSearchRelevance(t *testing.T) {
	track := domain.Track{Title: "Династия", Artist: "VILLIAN / madk1d"}
	for _, q := range []string{"madk1d", "Династия VILLIAN", "VILLIAN династия"} {
		if tracksearch.Relevance(track, q) == 0 {
			t.Errorf("missing %q", q)
		}
	}
	if tracksearch.Relevance(track, "unrelated") != 0 {
		t.Fatal("unrelated result")
	}
	exact := domain.Track{Title: "Song", Artist: "madk1d"}
	if tracksearch.Relevance(exact, "madk1d") <= tracksearch.Relevance(track, "madk1d") {
		t.Fatal("exact artist should rank first")
	}
}

func TestMergedSearchRanksAndPrefersPlayableCopies(t *testing.T) {
	local := []domain.Track{
		{ID: "local", Title: "Song", Artist: "Artist", Path: "song.mp3"},
		{ID: "partial", Title: "Artist's other song", Artist: "Other"},
	}
	online := []domain.Track{
		{ID: "duplicate", Title: "song", Artist: "artist", StreamURL: "https://example.test/song"},
		{ID: "exact", Title: "Artist", Artist: "Other", StreamURL: "https://example.test/exact"},
		{ID: "unrelated", Title: "Else", Artist: "Other"},
	}
	got := tracksearch.Merge(local, online, "artist")
	if len(got) != 3 || got[0].ID != "local" || got[1].ID != "exact" || got[2].ID != "partial" {
		t.Fatalf("unexpected merged results: %+v", got)
	}
}

func TestArtistCardLeavesRoomForTracksOnShortWindows(t *testing.T) {
	tracks := make([]domain.Track, 8)
	v := view{page: "artist", lang: "ru", artist: "Artist", artistSummary: "Summary", tracks: tracks, hasCurrent: true}
	s := buildScene(v, 1000, 620)
	visible := 0
	for _, e := range s.items {
		if strings.HasPrefix(e.action, "play:") {
			visible++
		}
	}
	if visible < 2 {
		t.Fatalf("artist card leaves only %d track rows", visible)
	}
}

func TestUnknownDurationDoesNotExposeSeek(t *testing.T) {
	for _, duration := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		var s scene
		addTimedSeek(&s, view{hasCurrent: true, duration: duration}, rect{0, 0, 300, 20})
		for _, e := range s.items {
			if e.action == "seek" || e.kind == "seekbar" {
				t.Fatalf("duration %v exposes an unusable seek control", duration)
			}
		}
	}
	var s scene
	addTimedSeek(&s, view{hasCurrent: true, duration: 180}, rect{0, 0, 300, 20})
	found := false
	for _, e := range s.items {
		found = found || e.action == "seek"
	}
	if !found {
		t.Fatal("known duration must allow seeking")
	}
}

func TestProfileStatisticsAndArtistSummaryFit(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		s := buildScene(view{page: "profile", lang: lang}, 1000, 620)
		found := false
		for offset := 0; offset <= s.maxScroll+100; offset += 100 {
			page := buildScene(view{page: "profile", lang: lang, scroll: offset}, 1000, 620)
			for _, e := range page.items {
				if e.action == "page:statistics" {
					found = true
					if e.box.W < 280 {
						t.Errorf("%s statistics button too narrow: %+v", lang, e.box)
					}
				}
			}
		}
		if !found {
			t.Fatal("missing statistics button")
		}
		s = buildScene(view{page: "artist", lang: lang, artist: "Artist", artistSummary: "Summary", artistURL: "https://example.com"}, 1000, 620)
		wrapped, link := false, false
		for _, e := range s.items {
			wrapped = wrapped || e.text == "Summary" && e.wrap && e.box.H >= 40
			link = link || e.action == "artist-link"
		}
		if !wrapped || !link {
			t.Fatal("artist summary or source link is missing")
		}
	}
}

func TestSettingsRowsAreClickableAndReleaseNotesWrap(t *testing.T) {
	s := buildScene(view{page: "settings", lang: "ru"}, 1000, 620)
	for _, e := range s.items {
		if e.kind == "target" && (e.action == "theme" || e.action == "language") {
			action, _ := s.hit(e.box.X+20, e.box.Y+e.box.H/2)
			if action != e.action {
				t.Errorf("settings row %s hit %q", e.action, action)
			}
		}
	}
	short := buildScene(view{page: "changelog", lang: "ru", infoLines: []string{"Short"}}, 800, 560)
	long := buildScene(view{page: "changelog", lang: "ru", infoLines: []string{strings.Repeat("Long release note ", 100)}}, 800, 560)
	if long.maxScroll <= short.maxScroll {
		t.Fatal("long release notes must increase the scrollable height")
	}
}

func TestWheelScrollStep(t *testing.T) {
	for _, delta := range []int{-600, 600} {
		if got := wheelScrollStep(delta, false); got != 15 {
			t.Errorf("row scroll %d: got %d", delta, got)
		}
		if got := wheelScrollStep(delta, true); got != 360 {
			t.Errorf("pixel scroll %d: got %d", delta, got)
		}
	}
	if got := wheelScrollStep(30, false); got != 3 {
		t.Errorf("small wheel delta: got %d", got)
	}
}
