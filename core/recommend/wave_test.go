package recommend

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
)

func TestWaveBalancesCurrentCreditsAndPreferences(t *testing.T) {
	var ranked []RankedTrack
	for _, artist := range []string{"Madk1d", "CUPSIZE", "Third", "Other"} {
		for i := 0; i < 20; i++ {
			ranked = append(ranked, RankedTrack{Track: domain.Track{
				ID: fmt.Sprintf("%s-%d", artist, i), Artist: artist,
			}})
		}
	}
	signals := Signals{
		CurrentArtists:   []string{"Madk1d", "CUPSIZE", "Third"},
		PreferredArtists: map[string]bool{"cupsize": true},
		ArtistPlayCounts: map[string]int{"cupsize": 20},
		DislikedArtists:  map[string]int{"third": 3},
	}
	mixed := mixCurrentArtists(ranked, signals)
	counts := make(map[string]int)
	for _, entry := range mixed[:24] {
		counts[entry.Track.Artist]++
	}
	if counts["Madk1d"] == 0 || counts["CUPSIZE"] <= counts["Madk1d"] ||
		counts["Third"] == 0 || counts["Third"] >= counts["Madk1d"] || counts["Other"] == 0 {
		t.Fatalf("unexpected mix: %v", counts)
	}
	seen := make(map[string]bool)
	for _, entry := range mixed {
		if seen[entry.Track.ID] {
			t.Fatalf("duplicate %s", entry.Track.ID)
		}
		seen[entry.Track.ID] = true
	}
	if len(seen) != len(ranked) {
		t.Fatalf("lost tracks: %d of %d", len(seen), len(ranked))
	}
}

func TestWaveCreditsAndSeedOrder(t *testing.T) {
	current := domain.Track{Artist: "Madk1d, CUPSIZE"}
	seeds := WaveArtistSeeds(current, []domain.Track{{Artist: "Other"}}, nil, 5)
	if !reflect.DeepEqual(seeds, []string{"Madk1d", "CUPSIZE", "Other"}) {
		t.Fatalf("missing current credits: %v", seeds)
	}
	ranked := Rank([]domain.Track{
		{ID: "a", Title: "A", Artist: "Madk1d"},
		{ID: "b", Title: "B", Artist: "CUPSIZE"},
		{ID: "c", Title: "C", Artist: "Madk1d, CUPSIZE"},
	}, Signals{CurrentArtists: domain.ArtistNames(current)})
	if len(ranked) != 3 || ranked[0].Track.ID != "a" || ranked[1].Track.ID != "b" {
		t.Fatalf("guest artist not interleaved: %+v", ranked)
	}
}

func TestWaveKeepsCollaborationAcrossSoloTracks(t *testing.T) {
	credits := AdvanceWaveArtists(nil, domain.Track{Artist: "Madk1d, CUPSIZE"})
	credits = AdvanceWaveArtists(credits, domain.Track{Artist: "Madk1d"})
	if !reflect.DeepEqual(credits, []string{"Madk1d", "CUPSIZE"}) {
		t.Fatalf("lost guest after solo track: %v", credits)
	}
	credits = AdvanceWaveArtists(credits, domain.Track{Artist: "Other"})
	if !reflect.DeepEqual(credits, []string{"Madk1d", "CUPSIZE"}) {
		t.Fatalf("unrelated track replaced the wave seeds: %v", credits)
	}
}

func TestWaveDoesNotLetLikedArtistFillTheQueue(t *testing.T) {
	var candidates []domain.Track
	for i := 0; i < 40; i++ {
		candidates = append(candidates, domain.Track{ID: fmt.Sprintf("favorite-%d", i), Title: fmt.Sprintf("Favorite %d", i), Artist: "Favorite"})
	}
	for _, artist := range []string{"Second", "Third", "Fourth", "Fifth"} {
		for i := 0; i < 8; i++ {
			candidates = append(candidates, domain.Track{ID: fmt.Sprintf("%s-%d", artist, i), Title: fmt.Sprintf("%s %d", artist, i), Artist: artist})
		}
	}
	ranked := Rank(candidates, Signals{
		BalanceCurrentCredits: true,
		CurrentArtists:        []string{"Favorite"},
		ArtistRatings:         map[string]int{"favorite": 1},
		PreferredArtists:      map[string]bool{"favorite": true},
		ArtistPlayCounts:      map[string]int{"favorite": 100},
	})
	counts := map[string]int{}
	for _, entry := range ranked[:12] {
		counts[entry.Track.Artist]++
	}
	if counts["Favorite"] > 4 || len(counts) < 4 {
		t.Fatalf("wave remains dominated by one artist: %v", counts)
	}
}
