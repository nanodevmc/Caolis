package main

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSmallWindowKeepsControlsReachable(t *testing.T) {
	track := domain.Track{ID: "track", Title: "Song", Artist: "Artist", Path: "song.mp3"}
	for _, size := range [][2]int{{704, 400}, {720, 440}, {768, 480}, {800, 520}} {
		for _, page := range []string{"home", "wave", "search", "artist", "settings", "profile", "outputs", "qr"} {
			v := view{page: page, lang: "ru", hasCurrent: true, current: track, tracks: []domain.Track{track}, artist: "Artist", artistURL: "https://example.com", profile: "Name", qr: "test"}
			s := buildScene(v, size[0], size[1])
			for _, e := range s.items {
				b := e.box
				if b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > size[1] {
					t.Errorf("%v %s: %s %q outside %+v", size, page, e.kind, e.action, b)
				}
				if e.kind == "target" && (e.action == "settings" || e.action == "folder" || len(e.action) >= 5 && e.action[:5] == "page:") {
					if a, _ := s.hit(b.X+b.W/2, b.Y+b.H/2); a != e.action {
						t.Errorf("%v %s: %s covered by %s", size, page, e.action, a)
					}
				}
			}
			if page == "home" || page == "wave" || page == "search" || page == "artist" {
				found := false
				for _, e := range s.items {
					if e.kind == "row" && e.action == "play:track" {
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
					v := view{page: page, lang: "ru", hasCurrent: current, current: track, tracks: []domain.Track{track}, artist: track.Artist, artistURL: "https://example.com", profile: "Name", overlayPage: "search"}
					s := buildScene(v, width, height)
					for i, e := range s.items {
						if !s.focusable(i) || e.kind == "row" {
							continue
						}
						b := e.box
						if a, _ := s.hit(b.X+b.W/2, b.Y+b.H/2); a != e.action {
							t.Fatalf("%dx%d current=%v %s: %s covered by %s", width, height, current, page, e.action, a)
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
		v := view{page: page, lang: "ru", hasCurrent: true, current: track, tracks: []domain.Track{track}, artist: track.Artist}
		before := buildScene(v, 704, 400)
		v.loading, v.searching = true, true
		after := buildScene(v, 704, 400)
		row := func(s scene) rect {
			for _, e := range s.items {
				if e.kind == "row" {
					return e.box
				}
			}
			return rect{}
		}
		if row(before) != row(after) || row(after).H == 0 {
			t.Errorf("%s: loading displaced the track row: %+v -> %+v", page, row(before), row(after))
		}
	}
}

func TestCompactSidebarDoesNotOverlap(t *testing.T) {
	for height := 350; height <= 720; height++ {
		for _, current := range []bool{false, true} {
			s := buildScene(view{page: "home", lang: "ru", hasCurrent: current}, 800, height)
			var library, settings rect
			for _, e := range s.items {
				if e.kind == "target" && e.action == "page:library" {
					library = e.box
				}
				if e.kind == "target" && e.action == "settings" && e.box.X < 100 {
					settings = e.box
				}
			}
			if library.H == 0 || settings.H == 0 || library.Y+library.H > settings.Y {
				t.Fatalf("height=%d current=%v: library=%+v settings=%+v", height, current, library, settings)
			}
		}
	}
}
