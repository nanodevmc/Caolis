package ui

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSearchAndProfileControls(t *testing.T) {
	for _, width := range []int{720, 900, 1200, 1920} {
		s := BuildScene(View{Page: "profile", Lang: "ru", Profile: "Nova"}, width, 600)
		if 2*s.Search.Y+s.Search.H != 2*31+46 {
			t.Errorf("%d: search edit is not centered in its pill", width)
		}
		for _, action := range []string{"profile-edit", "export", "import-qr", "import"} {
			found := false
			for offset := 0; offset <= s.MaxScroll+100; offset += 100 {
				page := BuildScene(View{Page: "profile", Lang: "ru", Profile: "Nova", Scroll: offset}, width, 600)
				for _, e := range page.Items {
					if e.Action == action {
						found = true
						box := e.Box
						if e.clip != (Rect{}) {
							box = box.Intersect(e.clip)
						}
						if hit, _ := page.Hit(box.X+box.W/2, box.Y+box.H/2); hit != action {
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
			v := View{Page: "library", Lang: "ru", HasCurrent: true, Playing: true, Current: domain.Track{ID: "one", Title: "Song"}}
			if open {
				v.Page, v.OverlayPage = "lyrics", "library"
			}
			s := BuildScene(v, width, 600)
			found := false
			for _, e := range s.Items {
				if e.Action == "toggle-lyrics" {
					found = true
					if hit, _ := s.Hit(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2); hit != "toggle-lyrics" {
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
