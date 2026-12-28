package model

import (
	"reflect"
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
)

func TestFavoriteArtistsUsePositiveRatingsAndDisplayCredits(t *testing.T) {
	ratings := map[string]int{"first": 1, "nova": 1, "other": -1, "unknown": 1}
	tracks := []domain.Track{{Artist: "First & Nova", Artists: []string{"First", "Nova"}}}
	got := favoriteArtists(ratings, tracks, "")
	want := []string{"First", "Nova", "unknown"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("favorite artists: got %v, want %v", got, want)
	}
}

func TestLibraryHidesDislikedTracks(t *testing.T) {
	m, err := NewModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := []domain.Track{{ID: "keep", Title: "Keep"}, {ID: "hide", Title: "Hide"}}
	m.Local.Upsert(tracks)
	if err := m.Stats.ToggleDisliked(tracks[1]); err != nil {
		t.Fatal(err)
	}
	m.Page = "library"
	m.RefreshTracks()
	if len(m.Tracks) != 1 || m.Tracks[0].ID != "keep" {
		t.Fatalf("library includes disliked tracks: %v", m.Tracks)
	}
}
