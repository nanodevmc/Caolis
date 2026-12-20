package ui

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSmallWindowKeepsControlsReachable(t *testing.T) {
	track := domain.Track{ID: "track", Title: "Song", Artist: "Artist", Path: "song.mp3"}
	for _, size := range [][2]int{{704, 400}, {720, 440}, {768, 480}, {800, 520}} {
		for _, page := range []string{"home", "wave", "search", "artist", "settings", "profile", "outputs", "qr"} {
			v := View{Page: page, Lang: "ru", HasCurrent: true, Current: track, Tracks: []domain.Track{track}, Artist: "Artist", ArtistURL: "https://example.com", Profile: "Name", Qr: "test"}
			s := BuildScene(v, size[0], size[1])
			for _, e := range s.Items {
				b := e.Box
				if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
					t.Errorf("%v %s: %s %q outside %+v", size, page, e.Kind, e.Action, b)
				}
				if e.Kind == "target" && (e.Action == "settings" || e.Action == "folder" || len(e.Action) >= 5 && e.Action[:5] == "page:") {
					if a, _ := s.Hit(b.X+b.W/2, b.Y+b.H/2); a != e.Action {
						t.Errorf("%v %s: %s covered by %s", size, page, e.Action, a)
					}
				}
			}
			if page == "home" || page == "wave" || page == "search" || page == "artist" {
				found := false
				for _, e := range s.Items {
					if e.Kind == "row" && e.Action == "play:track" {
						found = true
					}
				}
				if !found {
					t.Errorf("%v %s: no visible track", size, page)
				}
			}
		}
	}
}

func TestResponsiveControlHitTargets(t *testing.T) {
	track := domain.Track{ID: "track", Title: "Очень длинное название песни", Artist: "Very long artist name", Path: "song.mp3"}
	for _, width := range []int{704, 720, 768, 800, 900, 1024, 1200, 1920} {
		for height := 400; height <= 900; height += 13 {
			for _, current := range []bool{false, true} {
				for _, page := range []string{"home", "search", "artist", "settings", "profile", "outputs", "full", "lyrics"} {
					v := View{Page: page, Lang: "ru", HasCurrent: current, Current: track, Tracks: []domain.Track{track}, Artist: track.Artist, ArtistURL: "https://example.com", Profile: "Name", OverlayPage: "search"}
					s := BuildScene(v, width, height)
					for i, e := range s.Items {
						if !s.Focusable(i) || e.Kind == "row" {
							continue
						}
						b := e.Box
						if a, _ := s.Hit(b.X+b.W/2, b.Y+b.H/2); a != e.Action {
							t.Fatalf("%dx%d current=%v %s: %s covered by %s", width, height, current, page, e.Action, a)
						}
					}
				}
			}
		}
	}
}

func TestBackgroundPlaybackLoadingKeepsTrackList(t *testing.T) {
	track := domain.Track{ID: "track", Title: "Song", Artist: "Artist", Path: "song.mp3"}
	for _, page := range []string{"home", "search", "artist", "library", "wave"} {
		v := View{Page: page, Lang: "ru", HasCurrent: true, Current: track, Tracks: []domain.Track{track}, Artist: track.Artist}
		before := BuildScene(v, 704, 400)
		v.Loading, v.Searching = true, true
		after := BuildScene(v, 704, 400)
		row := func(s Scene) Rect {
			for _, e := range s.Items {
				if e.Kind == "row" {
					return e.Box
				}
			}
			return Rect{}
		}
		if row(before) != row(after) || row(after).H == 0 {
			t.Errorf("%s: loading displaced the track row: %+v -> %+v", page, row(before), row(after))
		}
	}
}

func TestCompactSidebarDoesNotOverlap(t *testing.T) {
	for height := 350; height <= 720; height++ {
		for _, current := range []bool{false, true} {
			s := BuildScene(View{Page: "home", Lang: "ru", HasCurrent: current}, 800, height)
			var library, settings Rect
			for _, e := range s.Items {
				if e.Kind == "target" && e.Action == "page:library" {
					library = e.Box
				}
				if e.Kind == "target" && e.Action == "settings" && e.Box.X < 100 {
					settings = e.Box
				}
			}
			if library.H == 0 || settings.H == 0 || library.Y+library.H > settings.Y {
				t.Fatalf("height=%d current=%v: library=%+v settings=%+v", height, current, library, settings)
			}
		}
	}
}
