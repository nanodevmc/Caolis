package main

import "testing"

func TestSearchAndProfileControls(t *testing.T) {
	for _, width := range []int{720, 900, 1200, 1920} {
		s := buildScene(view{page: "profile", lang: "ru", profile: "Nova"}, width, 600)
		if 2*s.search.Y+s.search.H != 2*31+46 {
			t.Errorf("%d: search edit is not centered in its pill", width)
		}
		for _, action := range []string{"export", "import-qr", "import"} {
			found := false
			for _, e := range s.items {
				if e.action == action {
					found = true
					if hit, _ := s.hit(e.box.X+e.box.W/2, e.box.Y+e.box.H/2); hit != action {
						t.Errorf("%d: %s covered by %s", width, action, hit)
					}
				}
			}
			if !found {
				t.Errorf("%d: missing %s", width, action)
			}
		}
	}
}
