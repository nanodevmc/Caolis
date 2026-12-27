package model

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestUnknownSearchesUseDifferentGenreFamilies(t *testing.T) {
	families := map[string]int{}
	for i, family := range unknownQueries {
		for _, query := range family {
			families[query] = i
		}
	}
	for range 50 {
		seen := map[int]bool{}
		queries := unknownSearches()
		if len(queries) != 4 {
			t.Fatalf("got %d queries", len(queries))
		}
		for _, query := range queries {
			family, ok := families[query]
			if !ok || seen[family] {
				t.Fatalf("repeated or unknown family: %v", queries)
			}
			seen[family] = true
		}
	}
}

func TestCollectUnknownDoesNotWaitForSlowProviders(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	stopped := make(chan struct{}, 3)
	search := func(ctx context.Context, query, source string) ([]domain.Track, error) {
		if source == "zaycev" {
			return []domain.Track{{ID: "found", StreamURL: "stream"}}, nil
		}
		<-ctx.Done()
		stopped <- struct{}{}
		return nil, ctx.Err()
	}
	tracks := collectUnknown(ctx, []string{"jazz"}, 10*time.Millisecond, search)
	if len(tracks) != 1 || tracks[0].ID != "found" || ctx.Err() != nil {
		t.Fatalf("did not return the fast result: %v, %v", tracks, ctx.Err())
	}
	for i := 0; i < 3; i++ {
		select {
		case <-stopped:
		case <-ctx.Done():
			t.Fatal("slow providers were not canceled")
		}
	}
}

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
