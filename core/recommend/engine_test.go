package recommend

import (
	"math"
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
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

func TestRankPrefersFreshSongsAndSeparatesArtists(t *testing.T) {
	candidates := []domain.Track{
		{ID: "old", Title: "A", Artist: "Same", PlayCount: 20},
		{ID: "fresh-one", Title: "B", Artist: "Same"},
		{ID: "fresh-two", Title: "C", Artist: "Different"},
	}
	got := Rank(candidates, Signals{
		ArtistPlayCounts: map[string]int{"same": 20},
		RecentlyPlayed:   map[string]bool{"old": true},
	})
	if got[0].Track.ID != "fresh-one" || got[1].Track.ID != "fresh-two" || got[2].Track.ID != "old" {
		t.Fatalf("expected a fresh mix before replaying history: %#v", got)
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

func TestRankCombinesLanguageAliasesFromImportedProfiles(t *testing.T) {
	got := Rank([]domain.Track{
		{ID: "en", Title: "A", Language: "en"},
		{ID: "ru", Title: "B", Language: "Русский"},
	}, Signals{LanguagePlayCounts: map[string]int{"ru-RU": 2, "Russian": 3, "eng": 4, "und": 100}})
	if got[0].Track.ID != "ru" || got[0].Score != 15 || got[1].Score != 12 {
		t.Fatalf("language aliases were not combined: %+v", got)
	}
}

func TestBoundedCountDoesNotOverflow(t *testing.T) {
	if got := boundedCount(int(^uint(0)>>1), 4, 24); got != 24 {
		t.Fatalf("large count: got %d, want 24", got)
	}
}

func TestRankUsesSharedAcousticProfile(t *testing.T) {
	profile := make([]float32, 128)
	similar := make([]float32, 128)
	different := make([]float32, 128)
	for i := 20; i < 30; i++ {
		profile[i], similar[i] = 1, 1
	}
	for i := 90; i < 100; i++ {
		different[i] = 1
	}
	got := Rank([]domain.Track{
		{ID: "different", Title: "A", AudioFeatures: different},
		{ID: "similar", Title: "B", AudioFeatures: similar},
	}, Signals{AudioProfile: profile})
	if got[0].Track.ID != "similar" {
		t.Fatalf("expected acoustic similarity to lead ranking: %+v", got)
	}
}

func TestDislikesLowerRelatedPreferenceSignals(t *testing.T) {
	disliked := domain.Track{ID: "a", Artist: "Artist", Genre: "Rock", Language: "Russian"}
	signals := (Signals{}).WithDislikes([]domain.Track{disliked, disliked})
	if signals.DislikedArtists["artist"] != 1 || signals.DislikedGenres["rock"] != 1 || signals.DislikedLanguages["russian"] != 1 {
		t.Fatalf("incorrect feedback counts: %+v", signals)
	}
	got := Rank([]domain.Track{disliked, {ID: "b", Artist: "Artist", Genre: "Rock", Language: "Russian"}, {ID: "c", Artist: "Other"}}, signals)
	if len(got) != 2 || got[0].Track.ID != "c" || got[1].Track.ID != "b" {
		t.Fatalf("unexpected ranking: %+v", got)
	}
}

func TestRankRecognizesIndividualCollaborationCredits(t *testing.T) {
	got := Rank([]domain.Track{
		{ID: "other", Title: "A", Artist: "Other"},
		{ID: "collab", Title: "B", Artist: "First & Nova", Artists: []string{"First", "Nova"}},
	}, Signals{
		PreferredArtists: map[string]bool{"nova": true},
		ArtistPlayCounts: map[string]int{"first": 2, "nova": 3},
	})
	if got[0].Track.ID != "collab" || got[0].Score != 16 {
		t.Fatalf("collaboration credits were not combined correctly: %+v", got)
	}
}

func TestRankSpreadsArtistsAndLearnsGuestCredits(t *testing.T) {
	tracks := []domain.Track{
		{ID: "a", Title: "A", Artist: "Madk1d"},
		{ID: "b", Title: "B", Artist: "Madk1d"},
		{ID: "c", Title: "C", Artist: "Madk1d"},
		{ID: "d", Title: "D", Artist: "Cupsize"},
		{ID: "e", Title: "E", Artist: "Another"},
	}
	got := Rank(tracks, Signals{ArtistPlayCounts: map[string]int{"madk1d, cupsize": 8}})
	if got[0].Score != 16 || got[0].Track.Artist == got[1].Track.Artist || got[1].Track.Artist == got[2].Track.Artist {
		t.Fatalf("expected guest credit and artist variety: %+v", got)
	}
	if got[0].Track.ID != "d" && got[1].Track.ID != "d" && got[2].Track.ID != "d" {
		t.Fatalf("collaborator was not included early: %+v", got)
	}
}

func TestInvalidAcousticFeaturesDoNotAffectRanking(t *testing.T) {
	valid := make([]float32, 128)
	valid[0] = 1
	for _, value := range []float32{-1, 2, float32(math.NaN()), float32(math.Inf(1))} {
		invalid := append([]float32(nil), valid...)
		invalid[0] = value
		if got := acousticSimilarity(invalid, valid); got != 0 {
			t.Fatalf("invalid feature %v scored %d", value, got)
		}
		if got := acousticSimilarity(valid, invalid); got != 0 {
			t.Fatalf("invalid profile %v scored %d", value, got)
		}
	}
}
