package recommend

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestRankUsesPreferencesAndAvoidsRecentRepeats(t *testing.T) {
	candidates := []domain.Track{
		{ID: "recent", Title: "A", Artist: "Nova", Genre: "indie", PlayCount: 2},
		{ID: "liked", Title: "B", Artist: "Other", Genre: "pop", Liked: true},
	}
	got := Rank(candidates, Signals{
		PreferredArtists: map[string]bool{"nova": true},
		PreferredGenres:  map[string]bool{"indie": true},
		RecentlyPlayed:   map[string]bool{"recent": true},
	})
	if len(got) != 2 || got[0].Track.ID != "liked" {
		t.Fatalf("unexpected ranking: %#v", got)
	}
}

func TestRankIsStableForEqualScores(t *testing.T) {
	got := Rank([]domain.Track{{ID: "b", Title: "Beta"}, {ID: "a", Title: "Alpha"}}, Signals{})
	if got[0].Track.ID != "a" {
		t.Fatalf("tie should sort by title, got %#v", got)
	}
}

func TestRankLearnsPreferredLanguageFromListeningHistory(t *testing.T) {
	candidates := []domain.Track{
		{ID: "en", Title: "A", Language: "English"},
		{ID: "ru", Title: "B", Language: "Russian"},
	}
	got := Rank(candidates, Signals{LanguagePlayCounts: map[string]int{"russian": 5}})
	if got[0].Track.ID != "ru" {
		t.Fatalf("expected the frequently played language to rank first: %#v", got)
	}
}
