package ui

import "testing"

func TestFavoriteArtistsNavigateToArtist(t *testing.T) {
	s := BuildScene(View{Page: "favorite-artists", Lang: "en", FavoriteArtists: []string{"Artist"}}, 1000, 700)
	for _, e := range s.Items {
		if e.Action == "artist:Artist" {
			if action, _ := s.Hit(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2); action != e.Action {
				t.Fatalf("artist row covered by %s", action)
			}
			return
		}
	}
	t.Fatal("missing favorite artist")
}
