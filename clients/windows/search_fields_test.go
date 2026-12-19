//go:build windows

package main

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestFieldSearchFiltersLocalAndOnlineTracks(t *testing.T) {
	artist := domain.Track{ID: "artist", Title: "Blue Moon", Artist: "Villian feat. madk1d", Path: "local.mp3"}
	title := domain.Track{ID: "title", Title: "Villian", Artist: "Other", StreamURL: "https://example.org/audio"}
	for _, tc := range []struct {
		query string
		id    string
	}{
		{"author:(Villian)", "artist"},
		{"author:madk1d song:(Blue Moon)", "artist"},
		{"song:Villian", "title"},
	} {
		got := mergeSearchResults([]domain.Track{artist}, []domain.Track{title}, tc.query)
		if len(got) != 1 || got[0].ID != tc.id {
			t.Errorf("%s: got %+v", tc.query, got)
		}
	}
	if got := mergeSearchResults([]domain.Track{artist}, []domain.Track{title}, "author:"); len(got) != 0 {
		t.Fatalf("empty author returned %+v", got)
	}
}
