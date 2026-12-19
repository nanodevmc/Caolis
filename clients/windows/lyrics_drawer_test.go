package main

import (
	"testing"
	"unicode/utf8"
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
	if got := lyricPrefix("Привет", 3); got != "При" {
		t.Fatalf("Unicode prefix: %q", got)
	}
}

func TestLyricsDrawerTransitionMovesOnlyPanel(t *testing.T) {
	s := buildScene(view{page: "lyrics", overlayPage: "home"}, 1200, 720)
	w := s.drawerBounds.W
	if drawerOffset(w, 0, 0) != w || drawerOffset(w, 0, drawerTransitionDuration) != 0 ||
		drawerOffset(0, w, 0) != 0 || drawerOffset(0, w, drawerTransitionDuration) != w {
		t.Fatal("invalid transition endpoints")
	}
	base, panel := drawerPaintScenes(s, 30)
	if len(base.items) != s.drawerStart || len(panel.items) == 0 {
		t.Fatal("missing scene layers")
	}
	if base.items[0].box != s.items[0].box || panel.items[0].box.X != s.items[s.drawerStart].box.X+30 {
		t.Fatal("transition moved the wrong layer")
	}
}
