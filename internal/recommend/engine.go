package recommend

import (
	"math"
	"sort"
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
)

type Signals struct {
	PreferredArtists   map[string]bool
	PreferredGenres    map[string]bool
	ArtistPlayCounts   map[string]int
	GenrePlayCounts    map[string]int
	LanguagePlayCounts map[string]int
	TrackPlayCounts    map[string]int
	TrackSkipCounts    map[string]int
	RecentlyPlayed     map[string]bool
	CurrentTrack       string
	AudioProfile       []float32
	DislikedTracks     map[string]bool
	DislikedArtists    map[string]int
	DislikedGenres     map[string]int
	DislikedLanguages  map[string]int
}

// WithDislikes adds reversible, explicit feedback to the ranking signals.
// Each track contributes once, even if it appears in the input more than once.
func (s Signals) WithDislikes(tracks []domain.Track) Signals {
	s.DislikedTracks = make(map[string]bool)
	s.DislikedArtists = make(map[string]int)
	s.DislikedGenres = make(map[string]int)
	s.DislikedLanguages = make(map[string]int)
	for _, track := range tracks {
		if track.ID == "" || s.DislikedTracks[track.ID] {
			continue
		}
		s.DislikedTracks[track.ID] = true
		add := func(value string, counts map[string]int) {
			if key := strings.ToLower(strings.TrimSpace(value)); key != "" {
				counts[key]++
			}
		}
		add(track.Artist, s.DislikedArtists)
		add(track.Genre, s.DislikedGenres)
		add(track.Language, s.DislikedLanguages)
	}
	return s
}

type RankedTrack struct {
	Track domain.Track `json:"track"`
	Score int          `json:"score"`
}

// Rank uses explainable local signals so recommendations can work without an
// account or a remote profiling service.
func Rank(candidates []domain.Track, signals Signals) []RankedTrack {
	ranked := make([]RankedTrack, 0, len(candidates))
	for _, track := range candidates {
		score := boundedCount(max(track.PlayCount, signals.TrackPlayCounts[track.ID]), 2, 14)
		score -= boundedCount(max(track.SkipCount, signals.TrackSkipCounts[track.ID]), 4, 24)
		if track.Disliked || signals.DislikedTracks[track.ID] {
			score -= 100
		}
		score -= boundedCount(signals.DislikedArtists[strings.ToLower(strings.TrimSpace(track.Artist))], 4, 16)
		score -= boundedCount(signals.DislikedGenres[strings.ToLower(strings.TrimSpace(track.Genre))], 2, 8)
		score -= boundedCount(signals.DislikedLanguages[strings.ToLower(strings.TrimSpace(track.Language))], 1, 4)
		if track.Liked {
			score += 20
		}
		if signals.PreferredArtists[strings.ToLower(track.Artist)] {
			score += 10
		}
		score += boundedCount(signals.ArtistPlayCounts[strings.ToLower(track.Artist)], 2, 18)
		if signals.PreferredGenres[strings.ToLower(track.Genre)] {
			score += 6
		}
		score += boundedCount(signals.GenrePlayCounts[strings.ToLower(track.Genre)], 2, 12)
		score += boundedCount(signals.LanguagePlayCounts[strings.ToLower(track.Language)], 3, 21)
		if signals.RecentlyPlayed[track.ID] || track.ID == signals.CurrentTrack {
			score -= 15
		}
		score += acousticSimilarity(track.AudioFeatures, signals.AudioProfile)
		ranked = append(ranked, RankedTrack{Track: track, Score: score})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].Score == ranked[j].Score {
			return strings.ToLower(ranked[i].Track.Title) < strings.ToLower(ranked[j].Track.Title)
		}
		return ranked[i].Score > ranked[j].Score
	})
	return ranked
}

func acousticSimilarity(features, profile []float32) int {
	if len(features) != 128 || len(profile) != len(features) {
		return 0
	}
	var dot, left, right float64
	for i, feature := range features {
		a, b := float64(feature), float64(profile[i])
		dot += a * b
		left += a * a
		right += b * b
	}
	if left == 0 || right == 0 {
		return 0
	}
	similarity := dot / (math.Sqrt(left) * math.Sqrt(right))
	if similarity < 0 {
		similarity = 0
	} else if similarity > 1 {
		similarity = 1
	}
	return int(similarity * 24)
}

func boundedCount(count, perPlay, limit int) int {
	if count <= 0 {
		return 0
	}
	if score := count * perPlay; score < limit {
		return score
	}
	return limit
}
