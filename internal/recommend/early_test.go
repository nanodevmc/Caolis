package recommend

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestEarlySkipPenaltiesAreWeightedAndBounded(t *testing.T) {
	tracks := []domain.Track{
		{ID: "a", Artist: "First", Artists: []string{"First", "Guest"}, Genre: "Rock"},
		{ID: "b", Artist: "Guest", Genre: "Rock"},
		{ID: "c", Artist: "Other", Genre: "Jazz"},
	}
	base := Rank(tracks, Signals{})
	weighted := Rank(tracks, Signals{
		EarlyTrackSkips:  map[string]float64{"a": 1},
		EarlyGenreSkips:  map[string]float64{"rock": 1},
		EarlyArtistSkips: map[string]float64{"guest": 1},
	})
	scores := func(items []RankedTrack) map[string]int {
		m := map[string]int{}
		for _, item := range items {
			m[item.Track.ID] = item.Score
		}
		return m
	}
	a, b := scores(base), scores(weighted)
	if a["a"]-b["a"] != 22 || a["b"]-b["b"] != 4 || a["c"] != b["c"] {
		t.Fatalf("base %v, weighted %v", a, b)
	}
	half := scores(Rank(tracks, Signals{EarlyTrackSkips: map[string]float64{"a": .5}}))
	if a["a"]-half["a"] != 9 {
		t.Fatalf("half weight: %v", half)
	}
}
