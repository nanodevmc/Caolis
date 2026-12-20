package app

import (
	"testing"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func TestTimedLyricRevealAcrossWrappedRows(t *testing.T) {
	lines := []lyricLine{{at: 10, text: "Привет мир сегодня"}, {at: 14, text: "Дальше"}}
	rows, starts := wrapLyrics(lines, 90, 16)
	if starts[1] < 2 {
		t.Fatal("expected a wrapped line")
	}
	first := timedLyricElement(element{}, 0, rows, starts, lines, 20)
	second := timedLyricElement(element{}, 1, rows, starts, lines, 20)
	if lyricVisualStep(first, 9) != -1 || lyricVisualStep(first, 14) != -1 {
		t.Fatal("inactive line should not be highlighted")
	}
	if lyricVisualStep(first, 13.9) != utf8.RuneCountInString(rows[0].text) || lyricVisualStep(second, 10) != 0 {
		t.Fatal("wrapped rows did not reveal in order")
	}
	if got := lyrictext.Prefix("Привет", 3); got != "При" {
		t.Fatalf("Unicode prefix: %q", got)
	}
}

func TestLyricsDrawerReflowsAndSlides(t *testing.T) {
	v := view{page: "lyrics", overlayPage: "full", hasCurrent: true}
	s := buildScene(v, 1200, 720)
	w := s.drawerBounds.W
	if drawerOffset(w, 0, 0) != w || drawerOffset(w, 0, drawerTransitionDuration) != 0 ||
		drawerOffset(0, w, 0) != 0 || drawerOffset(0, w, drawerTransitionDuration) != w {
		t.Fatal("invalid transition endpoints")
	}
	base, panel := drawerPaintScenes(s, 30, v)
	if len(base.items) == 0 || len(panel.items) == 0 {
		t.Fatal("missing scene layers")
	}
	if base.items[0].box.W != s.drawerBounds.X+30 || panel.items[0].box.X != s.items[s.drawerStart].box.X+30 {
		t.Fatal("transition moved the wrong layer")
	}
	for _, e := range s.items[:s.drawerStart] {
		if e.action == "lyrics" {
			t.Fatal("lyrics opener remains visible behind the drawer")
		}
		if b := e.box.intersect(e.clip); b.W > 0 && b.X+b.W > s.drawerBounds.X {
			t.Fatalf("base overlaps drawer: %+v", b)
		}
	}
}

func TestTimedLyricsCanSeekAndFade(t *testing.T) {
	v := view{page: "lyrics", overlayPage: "full", lyricFollows: true, position: 11, duration: 40,
		lyricLines: []lyricLine{{0, "first"}, {10, "current"}, {20, "next"}, {30, "far"}, {35, "last"}}}
	for _, width := range []int{720, 1024, 1366} {
		s := buildScene(v, width, 720)
		colors := map[string]string{}
		for _, e := range s.items[s.drawerStart:] {
			if e.kind != "lyric-line" {
				continue
			}
			colors[e.action] = e.color
			a, _ := s.hit(e.box.X+e.box.W/2, e.box.Y+e.box.H/2)
			if a != e.action {
				t.Fatalf("width %d: %s covered by %s", width, e.action, a)
			}
		}
		if colors["lyric-seek:1"] != "text" || colors["lyric-seek:2"] != "lyric-near" || colors["lyric-seek:4"] != "lyric-mid" {
			t.Fatalf("width %d: unexpected colors %v", width, colors)
		}
	}
}

func TestPlayerMorphEndsAtInAppPill(t *testing.T) {
	v := view{page: "home", hasCurrent: true, current: domain.Track{ID: "id", Title: "Song", Artist: "Artist"}, duration: 180}
	base := buildScene(v, 1366, 720)
	v.page = "full"
	full := buildScene(v, 1366, 720)
	if playerExpansion(0, true) != 0 || playerExpansion(playerTransitionDuration, true) != 1 ||
		playerExpansion(0, false) != 1 || playerExpansion(playerTransitionDuration, false) != 0 {
		t.Fatal("invalid player transition endpoints")
	}
	under, foreground, ok := playerMorphScenes(base, full, 0.5)
	if !ok || len(under.items) != len(base.items)-(base.playerEnd-base.playerStart) || len(foreground.items) < 3 {
		t.Fatal("player did not morph into its in-app pill")
	}
	if foreground.items[0].box != interpolateRect(base.playerBounds, rect{0, 0, 1366, 720}, 0.5) {
		t.Fatal("incorrect animated player bounds")
	}
}

func TestAnimationModeCycle(t *testing.T) {
	for from, want := range map[string]string{"on": "off", "off": "system", "system": "on", "": "on"} {
		if got := nextAnimationMode(from); got != want {
			t.Errorf("%q: got %q, want %q", from, got, want)
		}
	}
}
