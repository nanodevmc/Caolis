package recommend

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestExplainUsesMatchingSignals(t *testing.T) {
	track := domain.Track{ID: "a", Artist: "Artist", Genre: "Rock", Language: "ru", Liked: true}
	s := Signals{PreferredArtists: map[string]bool{"artist": true}, ArtistPlayCounts: map[string]int{"artist": 3},
		PreferredGenres: map[string]bool{"rock": true}, LanguagePlayCounts: map[string]int{"Russian": 4}}
	reasons := Explain(track, s)
	got := make(map[string]bool)
	for _, r := range reasons {
		got[r.Kind] = true
	}
	for _, kind := range []string{"liked", "artistPreferred", "artistPlays", "genrePreferred", "languagePlays"} {
		if !got[kind] {
			t.Errorf("missing %s: %+v", kind, reasons)
		}
	}
	if got := Explain(domain.Track{ID: "b"}, Signals{}); len(got) != 1 || got[0].Kind != "discovery" {
		t.Fatalf("fallback: %+v", got)
	}
}
