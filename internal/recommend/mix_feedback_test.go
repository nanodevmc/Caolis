package recommend

import (
	"fmt"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestRankBalancesCreditsAfterArtistFeedback(t *testing.T) {
	var tracks []domain.Track
	for _, artist := range []string{"First", "Guest", "Blocked", "Other"} {
		for i := 0; i < 20; i++ {
			tracks = append(tracks, domain.Track{ID: fmt.Sprintf("%s-%d", artist, i), Artist: artist, Title: fmt.Sprint(i)})
		}
	}
	ranked := Rank(tracks, Signals{
		BalanceCurrentCredits: true,
		CurrentArtists:        []string{"First", "Guest"},
		ArtistRatings:         map[string]int{"first": 1, "blocked": -1},
		DislikedTracks:        map[string]bool{"Guest-0": true},
	})
	counts := map[string]int{}
	for _, item := range ranked[:12] {
		counts[item.Track.Artist]++
		if item.Track.ID == "Guest-0" {
			t.Fatal("disliked track returned")
		}
	}
	if counts["First"] == 0 || counts["Guest"] == 0 {
		t.Fatalf("collaborator missing from opening mix: %v", counts)
	}
}

func TestLikedSpreadPreservesRelevanceWithinArtist(t *testing.T) {
	tracks := []RankedTrack{
		{Track: domain.Track{ID: "low", Artist: "A"}, Score: 10},
		{Track: domain.Track{ID: "high", Artist: "A"}, Score: 90},
	}
	got := spreadLiked(tracks, map[string]int{"a": 1}, "current", true)
	if got[0].Track.ID != "high" {
		t.Fatalf("higher scoring track should come first: %+v", got)
	}
}
