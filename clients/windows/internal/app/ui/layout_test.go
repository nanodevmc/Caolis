package ui

import (
	audiodevice "github.com/nanodevmc/caolis/windows/internal/app/audiodevice"
	lyrictext "github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
)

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
			v := View{Page: page, Lang: "ru", Theme: "dark-lime", Tracks: []domain.Track{track}, Current: track, HasCurrent: true, Duration: 200, Position: 30, LyricLines: []lyrictext.Line{{At: 0, Text: "line"}}, OverlayPage: "full", Outputs: []audiodevice.Device{{ID: "headset", Name: "Headset"}}}
			s := BuildScene(v, size[0], size[1])
			for _, e := range s.Items {
				if e.Action == "" {
					continue
				}
				if page == "lyrics" && (e.Action == "lyrics-panel" || s.DrawerBounds.Has(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2) && e.Action != "back" && e.Action != "edit-lyrics") {
					continue
				}
				b := e.Box
				if e.clip != (Rect{}) {
					b = b.Intersect(e.clip)
				}
				if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
					t.Errorf("%s %v: %s outside: %+v", page, size, e.Action, b)
					continue
				}
				x, y := b.X+b.W/2, b.Y+b.H/2
				if action, _ := s.Hit(x, y); action != e.Action {
					t.Errorf("%s %v: %s covered by %s", page, size, e.Action, action)
				}
			}
		}
	}
}

func TestLyricsDrawerKeepsBackgroundInteractive(t *testing.T) {
	s := BuildScene(View{Page: "lyrics", OverlayPage: "home", Lang: "en", HasCurrent: true}, 1200, 720)
	if action, _ := s.Hit(45, 138); action != "page:home" {
		t.Fatalf("background navigation: %q", action)
	}
	if action, _ := s.Hit(s.DrawerBounds.X+5, 400); action != "lyrics-panel" {
		t.Fatalf("drawer did not capture the click: %q", action)
	}
	var close, edit bool
	for _, e := range s.Items {
		close = close || e.Action == "back"
		edit = edit || e.Action == "edit-lyrics"
	}
	if !close || !edit || s.Search.W == 0 {
		t.Fatal("missing drawer controls")
	}
}

func TestTrackAnnotationsAreSeparatedInPlayerAndLists(t *testing.T) {
	track := domain.Track{ID: "song", Title: "Ты чё обиделась (hitmo.net)", Artist: "Madk1d", Path: "song.mp3"}
	for _, page := range []string{"home", "search", "full"} {
		v := View{Page: page, Lang: "ru", Current: track, Tracks: []domain.Track{track}, HasCurrent: true}
		found := false
		for _, e := range BuildScene(v, 1200, 720).Items {
			if e.Text == track.Title {
				t.Errorf("%s exposes the source annotation in the title", page)
			}
			found = found || e.Text == "Ты чё обиделась"
		}
		if !found {
			t.Errorf("%s is missing the clean title", page)
		}
	}
}

func TestNestedPagesExposeBackNavigation(t *testing.T) {
	for _, page := range []string{"themes", "languages", "quick-actions", "outputs", "artist", "profile", "queue"} {
		for _, size := range [][2]int{{800, 560}, {1024, 480}, {1200, 720}} {
			s := BuildScene(View{Page: page, Lang: "ru", HasCurrent: true}, size[0], size[1])
			found := false
			for _, e := range s.Items {
				if e.Action == "back" {
					found = true
					x, y := e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2
					if action, _ := s.Hit(x, y); action != "back" {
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
		s := BuildScene(View{Page: page, Lang: "en", Current: track, HasCurrent: true, Tracks: []domain.Track{track}}, 1200, 720)
		for _, name := range []string{"Artist One", "Artist Two"} {
			found := false
			for _, e := range s.Items {
				if e.Action == "artist:"+name {
					found = true
					if a, _ := s.Hit(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2); a != e.Action {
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
		v := View{Page: page, Lang: "en", Notice: "Feedback"}
		found := false
		for _, e := range BuildScene(v, 1200, 440).Items {
			if e.Text == v.Notice {
				found = true
				if e.Box.Y+e.Box.H > 440 {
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
	m := model.Model{Page: "lyrics", Tracks: []domain.Track{{ID: "search-result"}}}
	m.RefreshTracks()
	if len(m.Tracks) != 1 || m.Tracks[0].ID != "search-result" {
		t.Fatal("lyrics replaced the underlying page")
	}
}

func TestSearchShowsTotalTrackCount(t *testing.T) {
	s := BuildScene(View{Page: "search", Lang: "ru", Query: "Artist", Tracks: make([]domain.Track, 31)}, 1200, 720)
	for _, e := range s.Items {
		if e.Kind == "text" && strings.Contains(e.Text, "Треков: 31") {
			return
		}
	}
	t.Fatal("search result count is missing")
}

func TestLongTitleKeepsPlayerControlsOnScreen(t *testing.T) {
	v := View{Page: "full", Lang: "ru", HasCurrent: true, Current: domain.Track{Title: strings.Repeat("Очень длинное название ", 40)}}
	for _, size := range [][2]int{{800, 560}, {1024, 640}, {1200, 720}} {
		for _, e := range BuildScene(v, size[0], size[1]).Items {
			if e.Action != "" && (e.Box.Y < 0 || e.Box.Y+e.Box.H > size[1]) {
				t.Errorf("%v: %s outside screen: %+v", size, e.Action, e.Box)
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
			v := View{Page: page, Lang: "ru", Tracks: tracks, HasCurrent: current, Current: tracks[0]}
			s := BuildScene(v, 800, 560)
			first, last := false, false
			for _, e := range s.Items {
				first = first || e.Action == "play:0"
			}
			v.Scroll = s.MaxScroll
			for _, e := range BuildScene(v, 800, 560).Items {
				last = last || e.Action == "play:19"
			}
			if !first || !last {
				t.Errorf("%s current=%v: first=%v last=%v", page, current, first, last)
			}
		}
	}
}

func TestBottomSeekDoesNotOverlapOtherControls(t *testing.T) {
	for _, width := range []int{800, 900, 1024, 1200, 1920} {
		s := BuildScene(View{Page: "search", Lang: "ru", HasCurrent: true}, width, 640)
		var seek Rect
		for _, e := range s.Items {
			if e.Action == "seek" {
				seek = e.Box
			}
		}
		for _, e := range s.Items {
			if e.Action != "queue" && e.Action != "mini" && e.Action != "mute" && e.Action != "volume" {
				continue
			}
			b := e.Box
			if seek.X < b.X+b.W && b.X < seek.X+seek.W && seek.Y < b.Y+b.H && b.Y < seek.Y+seek.H {
				t.Errorf("width %d: seek overlaps %s", width, e.Action)
			}
		}
	}
}

func TestSceneElementsStayInsideWindow(t *testing.T) {
	track := domain.Track{ID: "track", Title: strings.Repeat("Длинное название ", 20), Artist: "Artist", Path: "track.mp3"}
	for _, size := range [][2]int{{800, 560}, {1024, 640}, {1366, 768}, {1920, 1080}} {
		for _, lang := range []string{"ru", "en"} {
			for _, page := range []string{"home", "wave", "search", "artist", "liked", "library", "queue", "settings", "themes", "languages", "quick-actions", "outputs", "profile", "full", "lyrics", "qr", "intro"} {
				v := View{Page: page, Lang: lang, Current: track, Tracks: []domain.Track{track}, HasCurrent: true, OverlayPage: "search", LyricLines: []lyrictext.Line{{Text: "Lyrics"}}, ArtistURL: "https://example.com"}
				for _, e := range BuildScene(v, size[0], size[1]).Items {
					b := e.Box
					if e.clip != (Rect{}) {
						b = b.Intersect(e.clip)
					}
					if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
						t.Errorf("%s %s %v: %s %q outside: %+v", page, lang, size, e.Kind, e.Action, b)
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
						v := View{Page: page, Lang: lang, Current: tracks[0], Tracks: tracks, HasCurrent: true, Scroll: scroll, OverlayPage: "search", OverlayScroll: scroll, LyricLines: []lyrictext.Line{{At: 0, Text: "A line"}}, Outputs: []audiodevice.Device{{ID: "speaker", Name: "Speaker"}}}
						for _, e := range BuildScene(v, width, height).Items {
							b := e.Box
							if e.clip != (Rect{}) {
								b = b.Intersect(e.clip)
							}
							if b.W < 0 || b.H < 0 || b.X < 0 || b.Y < 0 || b.X+b.W > width || b.Y+b.H > height {
								t.Fatalf("%s %s %dx%d scroll=%d: %s %q outside window: %+v", page, lang, width, height, scroll, e.Kind, e.Action, b)
							}
						}
					}
				}
			}
		}
	}
}

func TestScrollIndicatorTracksPosition(t *testing.T) {
	area := Rect{100, 20, 4, 200}
	var top, bottom Scene
	addScrollIndicator(&top, area, 0, 30, 5)
	addScrollIndicator(&bottom, area, 30, 30, 5)
	if len(top.Items) != 2 || len(bottom.Items) != 2 || top.Items[1].Box.Y != area.Y || bottom.Items[1].Box.Y+bottom.Items[1].Box.H != area.Y+area.H {
		t.Fatal("scroll indicator does not reach both ends")
	}
}

func TestHomeActionsStayWithinHero(t *testing.T) {
	for _, width := range []int{800, 900, 1024, 1200} {
		for height := 560; height <= 900; height += 10 {
			s := BuildScene(View{Page: "home", Lang: "ru", HasCurrent: true}, width, height)
			var hero Rect
			for _, e := range s.Items {
				if e.Kind == "panel" && e.background == "hero" {
					hero = e.Box
				}
			}
			for _, e := range s.Items {
				if e.Action == "play-wave" || (e.Action == "full" && e.Kind == "button") {
					b := e.Box
					if b.X < hero.X || b.Y < hero.Y || b.X+b.W > hero.X+hero.W || b.Y+b.H > hero.Y+hero.H {
						t.Errorf("%dx%d: %s outside hero", width, height, e.Action)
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

}

func TestSeekGeometry(t *testing.T) {
	var s Scene
	addSlider(&s, Rect{100, 20, 200, 20}, 0.5, "seek")
	for _, x := range []int{100, 150, 299} {
		if a, b := s.Hit(x, 30); a != "seek" || b.X != 100 || b.W != 200 {
			t.Fatalf("bad hit %d: %s %+v", x, a, b)
		}
	}
	if a, _ := s.Hit(300, 30); a != "" {
		t.Fatal("right edge should be exclusive")
	}
}

func TestLyricsParsing(t *testing.T) {
	lines := lyrictext.Parse(&lyrics.Record{SyncedLyrics: "[01:02.30][00:03.5] hello\n[00:04.007] world"})
	if len(lines) != 3 || math.Abs(lines[0].At-3.5) > 1e-8 || math.Abs(lines[1].At-4.007) > 1e-8 || lines[2].Text != "hello" {
		t.Fatalf("%+v", lines)
	}
	plain := lyrictext.Parse(&lyrics.Record{PlainLyrics: "one\ntwo"})
	if len(plain) != 2 || plain[0].At != -1 {
		t.Fatalf("%+v", plain)
	}
}

func TestWrappedLyricsKeepTimestampGroups(t *testing.T) {
	lines := []lyrictext.Line{{At: 0, Text: "A short line"}, {At: 2, Text: "A much longer line with several words and more words"}, {At: 4, Text: ""}, {At: 6, Text: strings.Repeat("Ж", 40)}}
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
	v := View{Page: "lyrics", Lang: "en", LyricLines: lines, LyricFollows: true, Position: 2.5}
	s := BuildScene(v, 800, 560)
	active := 0
	for _, e := range s.Items {
		if e.Kind == "lyric-line" && LyricVisualStep(e, v.Position) > 0 {
			active++
		}
	}
	if active < 1 {
		t.Fatal("active lyric is not highlighted")
	}
}

func BenchmarkLyricsScene(b *testing.B) {
	lines := make([]lyrictext.Line, 500)
	for i := range lines {
		lines[i] = lyrictext.Line{At: float64(i), Text: "A moderately long line of synchronized lyrics for rendering"}
	}
	v := View{Page: "lyrics", Lang: "en", LyricLines: lines, LyricFollows: true, Position: 200}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BuildScene(v, 1200, 720)
	}
}

func TestLyricLayoutCacheInvalidatesOnResizeOrNewLyrics(t *testing.T) {
	lines := []lyrictext.Line{{Text: "one two three four five"}}
	var cache LyricLayoutCache
	cache.Prepare(1, 200, lines)
	first := &cache.Rows[0]
	cache.Prepare(1, 200, lines)
	if first != &cache.Rows[0] {
		t.Fatal("unchanged lyrics were wrapped again")
	}
	cache.Prepare(1, 80, lines)
	if first == &cache.Rows[0] || len(cache.Rows) < 2 {
		t.Fatal("resize did not update wrapping")
	}
	cache.Prepare(2, 80, []lyrictext.Line{{Text: "new"}})
	if cache.Rows[0].text != "new" {
		t.Fatal("new lyrics reused stale rows")
	}
}

func BenchmarkCachedLyricsScene(b *testing.B) {
	lines := make([]lyrictext.Line, 500)
	for i := range lines {
		lines[i] = lyrictext.Line{At: float64(i), Text: "A moderately long line of synchronized lyrics for rendering"}
	}
	var cache LyricLayoutCache
	cache.Prepare(1, 508, lines)
	v := View{Page: "lyrics", Lang: "en", LyricLines: lines, LyricFollows: true, Position: 200, LyricsWrapped: true, WrappedLyrics: cache.Rows, LyricStarts: cache.Starts}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BuildScene(v, 1200, 720)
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
		s := BuildScene(View{Page: page, Lang: "ru", Theme: "dark-lime", HasCurrent: true}, 1200, 720)
		found := false
		for _, e := range s.Items {
			if e.Action == "toggle" {
				found = true
			}
			if page == "profile" && e.Action == "export" {
				t.Fatal("export must require a profile")
			}
		}
		if !found {
			t.Errorf("%s: missing player", page)
		}
	}
	for _, w := range []int{300, 340, 400} {
		s := BuildScene(View{Page: "mini", HasCurrent: true, QuickActions: []string{"like", "queue", "open-app", "settings", "shuffle"}}, w, 184)
		for _, e := range s.Items {
			if e.Action == "" {
				continue
			}
			b := e.Box
			if b.X < 0 || b.Y < 0 || b.X+b.W > w || b.Y+b.H > 184 {
				t.Errorf("%d: %s outside %+v", w, e.Action, b)
				continue
			}
			if a, _ := s.Hit(b.X+b.W/2, b.Y+b.H/2); a != e.Action {
				t.Errorf("%d: %s covered by %s", w, e.Action, a)
			}
		}
	}
}

func TestImportedCountsAndArtistMatching(t *testing.T) {
	got := model.MergeCounts(map[string]int{" Rock ": 2, "": 9}, map[string]int{"rock": 3, "Jazz": 1})
	if got["rock"] != 5 || got["jazz"] != 1 || len(got) != 2 {
		t.Fatalf("%v", got)
	}
	if stats := model.LanguageStats(map[string]int{"ru": 2, "Russian": 3, "en": 1}, "ru"); len(stats) != 2 || stats[0] != "Русский · 5" || stats[1] != "Английский · 1" {
		t.Fatalf("%v", stats)
	}
	track := domain.Track{Artist: "One", Artists: []string{"One", "Two"}}
	if !domain.ArtistMatches(track, "two") || domain.ArtistMatches(track, "Three") {
		t.Fatal("artist matching")
	}
}

func TestOutputStatusAndRetryRemainVisible(t *testing.T) {
	s := BuildScene(View{Page: "outputs", Lang: "ru", OutputStatus: localize.Translate("audioUnavailable", "ru")}, 720, 440)
	status, retry := false, false
	for _, e := range s.Items {
		if e.Kind == "text" && e.Text == localize.Translate("audioUnavailable", "ru") {
			status = e.Box.Y >= 0 && e.Box.Y+e.Box.H <= 440
		}
		if e.Action == "output-refresh" {
			retry = e.Box.Y >= 0 && e.Box.Y+e.Box.H <= 440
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
	v := View{Page: "artist", Lang: "ru", Artist: "Artist", ArtistSummary: "Summary", Tracks: tracks, HasCurrent: true}
	s := BuildScene(v, 1000, 620)
	visible := 0
	for _, e := range s.Items {
		if strings.HasPrefix(e.Action, "play:") {
			visible++
		}
	}
	if visible < 2 {
		t.Fatalf("artist card leaves only %d track rows", visible)
	}
}

func TestUnknownDurationDoesNotExposeSeek(t *testing.T) {
	for _, duration := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		var s Scene
		addTimedSeek(&s, View{HasCurrent: true, Duration: duration}, Rect{0, 0, 300, 20})
		for _, e := range s.Items {
			if e.Action == "seek" || e.Kind == "seekbar" {
				t.Fatalf("duration %v exposes an unusable seek control", duration)
			}
		}
	}
	var s Scene
	addTimedSeek(&s, View{HasCurrent: true, Duration: 180}, Rect{0, 0, 300, 20})
	found := false
	for _, e := range s.Items {
		found = found || e.Action == "seek"
	}
	if !found {
		t.Fatal("known duration must allow seeking")
	}
}

func TestProfileStatisticsAndArtistSummaryFit(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		s := BuildScene(View{Page: "profile", Lang: lang}, 1000, 620)
		found := false
		for offset := 0; offset <= s.MaxScroll+100; offset += 100 {
			page := BuildScene(View{Page: "profile", Lang: lang, Scroll: offset}, 1000, 620)
			for _, e := range page.Items {
				if e.Action == "page:statistics" {
					found = true
					if e.Box.W < 280 {
						t.Errorf("%s statistics button too narrow: %+v", lang, e.Box)
					}
				}
			}
		}
		if !found {
			t.Fatal("missing statistics button")
		}
		s = BuildScene(View{Page: "artist", Lang: lang, Artist: "Artist", ArtistSummary: "Summary", ArtistURL: "https://example.com"}, 1000, 620)
		wrapped, link := false, false
		for _, e := range s.Items {
			wrapped = wrapped || e.Text == "Summary" && e.wrap && e.Box.H >= 40
			link = link || e.Action == "artist-link"
		}
		if !wrapped || !link {
			t.Fatal("artist summary or source link is missing")
		}
	}
}

func TestSettingsRowsAreClickableAndReleaseNotesWrap(t *testing.T) {
	s := BuildScene(View{Page: "settings", Lang: "ru"}, 1000, 620)
	for _, e := range s.Items {
		if e.Kind == "target" && (e.Action == "theme" || e.Action == "language") {
			action, _ := s.Hit(e.Box.X+20, e.Box.Y+e.Box.H/2)
			if action != e.Action {
				t.Errorf("settings row %s hit %q", e.Action, action)
			}
		}
	}
	short := BuildScene(View{Page: "changelog", Lang: "ru", InfoLines: []string{"Short"}}, 800, 560)
	long := BuildScene(View{Page: "changelog", Lang: "ru", InfoLines: []string{strings.Repeat("Long release note ", 100)}}, 800, 560)
	if long.MaxScroll <= short.MaxScroll {
		t.Fatal("long release notes must increase the scrollable height")
	}
}

func TestWheelScrollStep(t *testing.T) {
	for _, delta := range []int{-600, 600} {
		if got := WheelScrollStep(delta, false); got != 15 {
			t.Errorf("row scroll %d: got %d", delta, got)
		}
		if got := WheelScrollStep(delta, true); got != 360 {
			t.Errorf("pixel scroll %d: got %d", delta, got)
		}
	}
	if got := WheelScrollStep(30, false); got != 3 {
		t.Errorf("small wheel delta: got %d", got)
	}
}
