package ui

import (
	"strings"
	"testing"
)

func TestAmbientStaysInToolbarAcrossPages(t *testing.T) {
	for _, page := range []string{"home", "search", "wave", "settings", "profile", "lyrics", "full"} {
		s := BuildScene(View{Page: page, OverlayPage: "home"}, 1100, 720)
		count := 0
		for _, e := range s.Items {
			if e.Kind == "ambient" {
				count++
				if e.Box.X < 0 || e.Box.Y < 0 || e.Box.X+e.Box.W > s.Width || e.Box.Y+e.Box.H > s.Height {
					t.Fatalf("%s: ambient outside viewport: %+v", page, e.Box)
				}
			}
		}
		if count != 1 {
			t.Errorf("%s: got %d ambient elements", page, count)
		}
	}
}

func TestBottomPlayerControlsDoNotOverlapAtCompactWidths(t *testing.T) {
	for width := 704; width <= 800; width++ {
		s := BuildScene(View{Page: "home", HasCurrent: true}, width, 640)
		var controls []Element
		for _, e := range s.Items {
			if e.Action == "toggle" || e.Action == "previous" || e.Action == "next" ||
				e.Action == "toggle-lyrics" || e.Action == "queue" || e.Action == "shuffle" ||
				e.Action == "repeat" || e.Action == "volume" || e.Action == "mute" || e.Action == "mini" {
				if e.Kind == "target" || e.Kind == "button" || e.Kind == "seekbar" {
					controls = append(controls, e)
				}
			}
		}
		for i, a := range controls {
			for _, b := range controls[i+1:] {
				if a.Action != b.Action && !strings.HasPrefix(a.Action, "page:") {
					if r := a.Box.Intersect(b.Box); r.W > 0 && r.H > 0 {
						t.Fatalf("width %d: %s overlaps %s", width, a.Action, b.Action)
					}
				}
			}
		}
	}
}

func TestArtistSummaryLeavesRoomForLink(t *testing.T) {
	summary := strings.Repeat("A long artist description with details. ", 12)
	s := BuildScene(View{Page: "artist", Artist: "Artist", ArtistSummary: summary, ArtistURL: "https://example.com"}, 1000, 1200)
	var text, link Rect
	for _, e := range s.Items {
		if e.Text == summary {
			text = e.Box
		}
		if e.Action == "artist-link" {
			link = e.Box
		}
	}
	if text.H <= 63 || link.Y < text.Y+text.H {
		t.Fatalf("summary and link overlap or are clipped: %+v %+v", text, link)
	}
}
