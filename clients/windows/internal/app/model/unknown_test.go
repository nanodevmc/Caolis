package model

import (
	"fmt"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestUnknownMixVariesArtistsAndRespectsBlockedTracks(t *testing.T) {
	var tracks []domain.Track
	for _, artist := range []string{"A", "B", "C"} {
		for i := 0; i < 10; i++ {
			tracks = append(tracks, domain.Track{ID: fmt.Sprintf("%s%d", artist, i), Artist: artist, Path: "track"})
		}
	}
	tracks = append(tracks, domain.Track{ID: "preview", Path: "track", Preview: true})
	mix := unknownMix(tracks, func(id string) bool { return id == "A0" })
	if len(mix) != 29 {
		t.Fatalf("got %d tracks", len(mix))
	}
	artists := map[string]bool{}
	for _, track := range mix[:3] {
		artists[track.Artist] = true
	}
	if len(artists) != 3 {
		t.Fatalf("first tracks lack variety: %v", artists)
	}
	for _, track := range mix {
		if track.ID == "A0" || track.Preview {
			t.Fatalf("blocked track returned: %s", track.ID)
		}
	}
}
