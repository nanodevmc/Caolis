package ui

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestRedesignedTransportAndNavigation(t *testing.T) {
	track := domain.Track{ID: "one", Title: "Track (source)", Artist: "Artist", Path: "track.mp3"}
	for _, width := range []int{704, 800, 1024, 1200, 1920} {
		for _, height := range []int{400, 440, 560, 720} {
			s := BuildScene(View{Page: "home", Lang: "ru", HasCurrent: true, Current: track, Tracks: []domain.Track{track}, Duration: 180}, width, height)
			for _, action := range []string{"page:home", "page:search", "toggle", "toggle-lyrics", "full", "seek"} {
				found := false
				for _, e := range s.Items {
					if e.Action != action {
						continue
					}
					b := e.Box
					if e.clip != (Rect{}) {
						b = b.Intersect(e.clip)
					}
					if b.W > 0 && b.H > 0 {
						got, _ := s.Hit(b.X+b.W/2, b.Y+b.H/2)
						if got != action {
							t.Errorf("%dx%d: %s covered by %s", width, height, action, got)
						}
						found = true
					}
				}
				if !found {
					t.Errorf("%dx%d: missing %s", width, height, action)
				}
			}
		}
	}
}
