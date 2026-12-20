package ui

import (
	"testing"

	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

func TestArtistFeedbackControlsReflectRating(t *testing.T) {
	for _, rating := range []int{-1, 0, 1} {
		scene := BuildScene(View{Page: "artist", Lang: "ru", Artist: "Artist", ArtistRating: rating}, 1200, 720)
		found := make(map[string]Element)
		for _, item := range scene.Items {
			if item.Action == "artist-like" || item.Action == "artist-dislike" {
				found[item.Action] = item
			}
		}
		like, dislike := found["artist-like"], found["artist-dislike"]
		if like.Text == "" || dislike.Text == "" {
			t.Fatalf("missing rating controls for %d", rating)
		}
		if (like.background == "accent") != (rating == 1) || (dislike.background == "accent") != (rating == -1) {
			t.Fatalf("incorrect selected controls for %d", rating)
		}
		key := "likeArtist"
		if rating == 1 {
			key = "unlikeArtist"
		}
		if like.Text != localize.Translate(key, "ru") {
			t.Fatalf("incorrect label for %d: %s", rating, like.Text)
		}
	}
}
