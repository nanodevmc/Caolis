package recommend

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestArtistFeedbackSamplesDislikesAndReservesLikedSlots(t *testing.T) {
	var candidates []RankedTrack
	for _, artist := range []string{"Liked", "Other", "Disliked"} {
		count := 1200
		if artist == "Disliked" {
			count = 4000
		}
		for i := 0; i < count; i++ {
			candidates = append(candidates, RankedTrack{Track: domain.Track{
				ID: fmt.Sprintf("%s-%d", artist, i), Artist: artist,
			}})
		}
	}
	signals := Signals{CurrentTrack: "seed", ArtistRatings: map[string]int{" liked ": 1, "DISLIKED": -1}}
	got := applyArtistFeedback(candidates, signals)
	disliked, liked := 0, 0
	for _, item := range got {
		if item.Track.Artist == "Disliked" {
			disliked++
		}
	}
	if disliked < 900 || disliked > 1100 {
		t.Fatalf("disliked sample = %d / 4000", disliked)
	}
	for _, item := range got[:160] {
		if item.Track.Artist == "Liked" {
			liked++
		}
	}
	if liked != 40 {
		t.Fatalf("liked slots = %d / 160", liked)
	}
	if again := applyArtistFeedback(candidates, signals); !reflect.DeepEqual(got, again) {
		t.Fatal("the same queue should have a stable order")
	}
}

func TestArtistFeedbackUsesEveryCreditAndNeverReturnsDislikedTrack(t *testing.T) {
	tracks := []domain.Track{
		{ID: "duet", Artist: "A, B", Artists: []string{"A", "B"}},
		{ID: "blocked", Artist: "A"},
		{ID: "other", Artist: "C"},
	}
	got := Rank(tracks, Signals{ArtistRatings: map[string]int{"b": -1}, DislikedTracks: map[string]bool{"blocked": true}})
	for _, item := range got {
		if item.Track.ID == "blocked" {
			t.Fatal("disliked track returned")
		}
	}
	expected := feedbackHash("dislike", "duet")%4 == 0
	found := false
	for _, item := range got {
		found = found || item.Track.ID == "duet"
	}
	if found != expected {
		t.Fatalf("collaborator rating ignored: %+v", got)
	}
}

func TestLikedArtistsShareSlotsAcrossDifferentCatalogSizes(t *testing.T) {
	var candidates []RankedTrack
	for _, artist := range []string{"Large", "Small", "Other"} {
		n := 100
		if artist == "Small" {
			n = 12
		}
		for i := 0; i < n; i++ {
			candidates = append(candidates, RankedTrack{Track: domain.Track{
				ID: fmt.Sprintf("%s-%d", artist, i), Artist: artist,
			}})
		}
	}
	got := applyArtistFeedback(candidates, Signals{
		CurrentTrack: "seed", ArtistRatings: map[string]int{"large": 1, "small": 1},
	})
	counts := make(map[string]int)
	for _, item := range got[:48] {
		counts[item.Track.Artist]++
	}
	if counts["Small"] < 6 || counts["Large"] < 6 || counts["Small"]-counts["Large"] > 1 || counts["Large"]-counts["Small"] > 1 {
		t.Fatalf("liked artists should share slots: %v", counts)
	}
}

func TestDiscoveryKeepsOriginalSeedsAndAddsLikedArtists(t *testing.T) {
	got := DiscoveryArtists([]string{"A", "B", "C", "D", "E"}, map[string]int{"F": 1, "G": -1}, 6)
	want := []string{"A", "B", "C", "f", "D", "E"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("seeds = %v, want %v", got, want)
	}
}

func TestRefreshingQueueDoesNotPostponeLikedArtists(t *testing.T) {
	candidates := []RankedTrack{
		{Track: domain.Track{ID: "liked", Artist: "Liked"}},
		{Track: domain.Track{ID: "other", Artist: "Other"}},
		{Track: domain.Track{ID: "another", Artist: "Other"}},
		{Track: domain.Track{ID: "third", Artist: "Other"}},
	}
	first := 0
	for i := 0; i < 400; i++ {
		got := applyArtistFeedback(candidates, Signals{
			CurrentTrack: fmt.Sprintf("current-%d", i), ArtistRatings: map[string]int{"liked": 1},
		})
		if got[0].Track.Artist == "Liked" {
			first++
		}
	}
	if first < 75 || first > 125 {
		t.Fatalf("liked artist appeared first %d / 400 times", first)
	}
}

func TestCurrentTrackDoesNotConsumeLikedSlot(t *testing.T) {
	candidates := []RankedTrack{
		{Track: domain.Track{ID: "current", Artist: "Liked"}},
		{Track: domain.Track{ID: "next", Artist: "Liked"}},
		{Track: domain.Track{ID: "other", Artist: "Other"}},
	}
	got := applyArtistFeedback(candidates, Signals{
		CurrentTrack: "current", ArtistRatings: map[string]int{"liked": 1},
	})
	if got[len(got)-1].Track.ID != "current" {
		t.Fatalf("current track should follow upcoming tracks: %v", got)
	}
}
