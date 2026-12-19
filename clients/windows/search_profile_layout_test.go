package main

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSearchAndProfileControls(t *testing.T) {
	for _, width := range []int{720, 900, 1200, 1920} {
		s := buildScene(view{page: "profile", lang: "ru", profile: "Nova"}, width, 600)
		if 2*s.search.Y+s.search.H != 2*31+46 {
			t.Errorf("%d: search edit is not centered in its pill", width)
		}
		for _, action := range []string{"profile-edit", "export", "import-qr", "import"} {
			found := false
			for offset := 0; offset <= s.maxScroll+100; offset += 100 {
				page := buildScene(view{page: "profile", lang: "ru", profile: "Nova", scroll: offset}, width, 600)
				for _, e := range page.items {
					if e.action == action {
						found = true
						box := e.box
						if e.clip != (rect{}) {
							box = box.intersect(e.clip)
						}
						if hit, _ := page.hit(box.X+box.W/2, box.Y+box.H/2); hit != action {
							t.Errorf("%d: %s covered by %s", width, action, hit)
						}
					}
				}
			}
			if !found {
				t.Errorf("%d: missing %s", width, action)
			}
		}
	}
}

func TestBottomLyricsButtonKeepsCurrentPage(t *testing.T) {
	for _, width := range []int{720, 900, 1200, 1920} {
		for _, open := range []bool{false, true} {
			v := view{page: "library", lang: "ru", hasCurrent: true, playing: true, current: domain.Track{ID: "one", Title: "Song"}}
			if open {
				v.page, v.overlayPage = "lyrics", "library"
			}
			s := buildScene(v, width, 600)
			found := false
			for _, e := range s.items {
				if e.action == "toggle-lyrics" {
					found = true
					if hit, _ := s.hit(e.box.X+e.box.W/2, e.box.Y+e.box.H/2); hit != "toggle-lyrics" {
						t.Errorf("width %d, open %v: button covered by %s", width, open, hit)
					}
				}
			}
			if !found {
				t.Errorf("width %d, open %v: missing bottom lyrics button", width, open)
			}
		}
	}
}
