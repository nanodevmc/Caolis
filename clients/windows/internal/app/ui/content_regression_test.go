package ui

import (
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
	"github.com/nanodevmc/caolis/windows/internal/app/tracksearch"
	"math"
	"strings"
	"testing"
)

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
