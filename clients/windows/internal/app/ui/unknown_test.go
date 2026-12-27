package ui

import "testing"

func TestUnknownModeAvailableOnHome(t *testing.T) {
	for _, size := range [][2]int{{704, 400}, {800, 600}, {1280, 800}} {
		s := BuildScene(View{Page: "home", Lang: "ru"}, size[0], size[1])
		found := false
		for _, e := range s.Items {
			if e.Action == "play-unknown" {
				found = true
			}
		}
		if !found {
			t.Errorf("%v: discovery action missing", size)
		}
	}
}
