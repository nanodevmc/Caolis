package model

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/tracksearch"
)

func TestArtistMatchesCollaborations(t *testing.T) {
	for _, tc := range []struct {
		track domain.Track
		name  string
		want  bool
	}{
		{domain.Track{Artist: "CUPSIZE"}, "Cupsize", true},
		{domain.Track{Artist: "СМН/CUPSIZE"}, "CUPSIZE", true},
		{domain.Track{Artist: "СМН / CUPSIZE"}, "CUPSIZE", true},
		{domain.Track{Artist: "A feat. CUPSIZE"}, "CUPSIZE", true},
		{domain.Track{Artists: []string{"A", "CUPSIZE"}}, "Cupsize", true},
		{domain.Track{Artist: "CUPSIZE2"}, "CUPSIZE", false},
	} {
		if got := domain.ArtistMatches(tc.track, tc.name); got != tc.want {
			t.Errorf("ArtistMatches(%v, %q) = %v", tc.track.Artist, tc.name, got)
		}
	}
}

func TestMergeArtistTracksPrefersPlayable(t *testing.T) {
	linked := domain.Track{ID: "link", Title: "Song", Artist: "Artist", PageURL: "https://example.com"}
	stream := domain.Track{ID: "stream", Title: "Song", Artist: "Artist", StreamURL: "stream"}
	other := domain.Track{ID: "other", Title: "Other", Artist: "Someone else", StreamURL: "stream"}
	got := tracksearch.MergeArtists(nil, []domain.Track{linked}, "Artist")
	got = tracksearch.MergeArtists(got, []domain.Track{stream, other}, "Artist")
	if len(got) != 1 || got[0].ID != "stream" {
		t.Fatalf("expected the playable recording, got %+v", got)
	}
}
