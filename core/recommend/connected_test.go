package recommend

import (
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
)

func TestConnectedDiscoveriesStopsAtDirectCollaborators(t *testing.T) {
	local := []domain.Track{{ID: "local", Artist: "A"}}
	discovered := []domain.Track{
		{ID: "collab", Artists: []string{"A", "B"}},
		{ID: "guest", Artist: "B"},
		{ID: "drift", Artists: []string{"B", "C"}},
		{ID: "too-far", Artist: "C"},
		{ID: "unknown", Artist: "D"},
		{ID: "exploration", Artist: "A", ExplorationOnly: true},
	}
	got := ConnectedDiscoveries(local, discovered, nil)
	if len(got) != 3 || got[0].ID != "collab" || got[1].ID != "guest" || got[2].ID != "drift" {
		t.Fatalf("unexpected connected tracks: %+v", got)
	}
}

func TestWavePrefersVarietyAmongComparableTracks(t *testing.T) {
	var ranked []RankedTrack
	for i := 0; i < 12; i++ {
		ranked = append(ranked, RankedTrack{Track: domain.Track{ID: string(rune('a' + i)), Artist: "Favorite"}, Score: 100})
	}
	ranked = append(ranked,
		RankedTrack{Track: domain.Track{ID: "b2", Artist: "Collaborator"}, Score: 97},
		RankedTrack{Track: domain.Track{ID: "c2", Artist: "Other familiar"}, Score: 96},
		RankedTrack{Track: domain.Track{ID: "far", Artist: "Unrelated"}, Score: 10},
	)
	got := diversifyWave(ranked)
	if got[0].Track.Artist == got[1].Track.Artist || got[2].Track.ID == "far" {
		t.Fatalf("unexpected ordering: %+v", got[:3])
	}
}
