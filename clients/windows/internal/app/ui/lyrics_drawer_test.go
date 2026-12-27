package ui

import ()

import (
	"testing"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func TestTimedLyricRevealAcrossWrappedRows(t *testing.T) {
	lines := []lyrictext.Line{{At: 10, Text: "Привет мир сегодня"}, {At: 14, Text: "Дальше"}}
	rows, starts := wrapLyrics(lines, 90, 16)
	if starts[1] < 2 {
		t.Fatal("expected a wrapped line")
	}
	first := timedLyricElement(Element{}, 0, rows, starts, lines, 20)
	second := timedLyricElement(Element{}, 1, rows, starts, lines, 20)
	if LyricVisualStep(first, 9) != -1 || LyricVisualStep(first, 14) != -1 {
		t.Fatal("inactive line should not be highlighted")
	}
	if LyricVisualStep(first, 13.9) != utf8.RuneCountInString(rows[0].text) || LyricVisualStep(second, 10) != 0 {
		t.Fatal("wrapped rows did not reveal in order")
	}
	if got := lyrictext.Prefix("Привет", 3); got != "При" {
		t.Fatalf("Unicode prefix: %q", got)
	}
}

func TestLyricsDrawerReflowsAndSlides(t *testing.T) {
	v := View{Page: "lyrics", OverlayPage: "full", HasCurrent: true}
	s := BuildScene(v, 1200, 720)
	w := s.DrawerBounds.W
	if DrawerOffset(w, 0, 0) != w || DrawerOffset(w, 0, DrawerTransitionDuration) != 0 ||
		DrawerOffset(0, w, 0) != 0 || DrawerOffset(0, w, DrawerTransitionDuration) != w {
		t.Fatal("invalid transition endpoints")
	}
	base, panel := DrawerPaintScenes(s, 30, v)
	if len(base.Items) == 0 || len(panel.Items) == 0 {
		t.Fatal("missing scene layers")
	}
	if base.Items[0].Box.W != s.DrawerBounds.X+30 || panel.Items[0].Box.X != s.Items[s.drawerStart].Box.X+30 {
		t.Fatal("transition moved the wrong layer")
	}
	for _, e := range s.Items[:s.drawerStart] {
		if e.Action == "lyrics" {
			t.Fatal("lyrics opener remains visible behind the drawer")
		}
		if b := e.Box.Intersect(e.clip); b.W > 0 && b.X+b.W > s.DrawerBounds.X {
			t.Fatalf("base overlaps drawer: %+v", b)
		}
	}
}

func TestTimedLyricsCanSeekAndFade(t *testing.T) {
	v := View{Page: "lyrics", OverlayPage: "full", LyricFollows: true, Position: 11, Duration: 40,
		LyricLines: []lyrictext.Line{{At: 0, Text: "first"}, {At: 10, Text: "current"}, {At: 20, Text: "next"}, {At: 30, Text: "far"}, {At: 35, Text: "last"}}}
	for _, width := range []int{720, 1024, 1366} {
		s := BuildScene(v, width, 720)
		fades := map[string]float64{}
		for _, e := range s.Items[s.drawerStart:] {
			if e.Kind != "lyric-line" {
				continue
			}
			fades[e.Action] = e.fade
			a, _ := s.Hit(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2)
			if a != e.Action {
				t.Fatalf("width %d: %s covered by %s", width, e.Action, a)
			}
		}
		if fades["lyric-seek:1"] != 0 || fades["lyric-seek:2"] <= 0 ||
			fades["lyric-seek:3"] <= fades["lyric-seek:2"] || fades["lyric-seek:4"] <= fades["lyric-seek:3"] {
			t.Fatalf("width %d: unexpected fades %v", width, fades)
		}
	}
}

func TestPlayerMorphEndsAtInAppPill(t *testing.T) {
	v := View{Page: "home", HasCurrent: true, Current: domain.Track{ID: "id", Title: "Song", Artist: "Artist"}, Duration: 180}
	base := BuildScene(v, 1366, 720)
	v.Page = "full"
	full := BuildScene(v, 1366, 720)
	if PlayerExpansion(0, true) != 0 || PlayerExpansion(PlayerTransitionDuration, true) != 1 ||
		PlayerExpansion(0, false) != 1 || PlayerExpansion(PlayerTransitionDuration, false) != 0 {
		t.Fatal("invalid player transition endpoints")
	}
	under, foreground, ok := PlayerMorphScenes(base, full, 0.5)
	if !ok || len(under.Items) != len(base.Items)-(base.playerEnd-base.playerStart) || len(foreground.Items) < 3 {
		t.Fatal("player did not morph into its in-app pill")
	}
	if foreground.Items[0].Box != interpolateRect(base.playerBounds, Rect{0, 0, 1366, 720}, 0.5) {
		t.Fatal("incorrect animated player bounds")
	}
}

func TestAnimationModeCycle(t *testing.T) {
	for from, want := range map[string]string{"on": "off", "off": "system", "system": "on", "": "on"} {
		if got := NextAnimationMode(from); got != want {
			t.Errorf("%q: got %q, want %q", from, got, want)
		}
	}
}
