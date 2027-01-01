package recommend

import (
	"math"
	"sort"
	"strings"

	"github.com/nanodevmc/caolis/core/domain"
)

type Signals struct {
	// BalanceCurrentCredits keeps collaborators represented after artist feedback.
	BalanceCurrentCredits bool
	EarlyTrackSkips       map[string]float64
	EarlyGenreSkips       map[string]float64
	EarlyArtistSkips      map[string]float64
	ArtistRatings         map[string]int
	PreferredArtists      map[string]bool
	PreferredGenres       map[string]bool
	ArtistPlayCounts      map[string]int
	GenrePlayCounts       map[string]int
	LanguagePlayCounts    map[string]int
	TrackPlayCounts       map[string]int
	TrackSkipCounts       map[string]int
	RecentlyPlayed        map[string]bool
	CurrentTrack          string
	CurrentArtists        []string
	AudioProfile          []float32
	DislikedTracks        map[string]bool
	DislikedArtists       map[string]int
	DislikedGenres        map[string]int
	DislikedLanguages     map[string]int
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
		for _, artist := range domain.ArtistNames(track) {
			add(artist, s.DislikedArtists)
		}
		add(track.Genre, s.DislikedGenres)
		add(domain.LanguageKey(track.Language), s.DislikedLanguages)
	}
	return s
}

type RankedTrack struct {
	Track domain.Track `json:"track"`
	Score int          `json:"score"`
}

// Reason describes a positive signal used by Rank. Values are display names.
type Reason struct {
	Kind, Value string
	Count       int
}

func Explain(track domain.Track, s Signals) []Reason {
	var reasons []Reason
	if track.Liked {
		reasons = append(reasons, Reason{Kind: "liked"})
	}
	for _, artist := range domain.ArtistNames(track) {
		key := strings.ToLower(strings.TrimSpace(artist))
		if s.PreferredArtists[key] || s.ArtistRatings[key] == 1 {
			reasons = append(reasons, Reason{Kind: "artistPreferred", Value: artist})
		}
		if n := s.ArtistPlayCounts[key]; n > 0 {
			reasons = append(reasons, Reason{Kind: "artistPlays", Value: artist, Count: n})
		}
	}
	genre := strings.ToLower(strings.TrimSpace(track.Genre))
	if genre != "" && s.PreferredGenres[genre] {
		reasons = append(reasons, Reason{Kind: "genrePreferred", Value: track.Genre})
	}
	if n := s.GenrePlayCounts[genre]; genre != "" && n > 0 {
		reasons = append(reasons, Reason{Kind: "genrePlays", Value: track.Genre, Count: n})
	}
	language := domain.LanguageKey(track.Language)
	count := 0
	for name, n := range s.LanguagePlayCounts {
		if domain.LanguageKey(name) == language && language != "" && n > 0 {
			count += n
		}
	}
	if count > 0 {
		reasons = append(reasons, Reason{Kind: "languagePlays", Value: language, Count: count})
	}
	if acousticSimilarity(track.AudioFeatures, s.AudioProfile) > 0 {
		reasons = append(reasons, Reason{Kind: "sound"})
	}
	if len(reasons) == 0 {
		reasons = append(reasons, Reason{Kind: "discovery"})
	}
	return reasons
}

// Rank uses explainable local signals so recommendations can work without an
// account or a remote profiling service.
func Rank(candidates []domain.Track, signals Signals) []RankedTrack {
	type entry struct {
		index, score int
		title        string
		artists      []string
	}
	entries := make([]entry, 0, len(candidates))
	// Providers and imported profiles may use different tags for the same language.
	languagePlays := make(map[string]int, len(signals.LanguagePlayCounts))
	for name, count := range signals.LanguagePlayCounts {
		if key := domain.LanguageKey(name); key != "" && count > 0 {
			languagePlays[key] = min(1_000_000, languagePlays[key]+min(count, 1_000_000))
		}
	}
	// Older profiles may store a whole collaboration as a single artist.
	// Give each credited performer the listening signal when importing it.
	artistPlays := make(map[string]int, len(signals.ArtistPlayCounts))
	for credit, count := range signals.ArtistPlayCounts {
		if count <= 0 {
			continue
		}
		for _, name := range domain.ArtistNames(domain.Track{Artist: credit}) {
			key := strings.ToLower(name)
			artistPlays[key] = min(1_000_000, artistPlays[key]+min(count, 1_000_000))
		}
	}
	preferredArtists := make(map[string]bool, len(signals.PreferredArtists))
	for credit, preferred := range signals.PreferredArtists {
		if preferred {
			for _, name := range domain.ArtistNames(domain.Track{Artist: credit}) {
				preferredArtists[strings.ToLower(name)] = true
			}
		}
	}
	// Artists, genres and languages repeat across a library. Normalize each
	// distinct value once, and never lowercase titles inside the sort.
	lowercase := make(map[string]string)
	lower := func(value string) string {
		if v, ok := lowercase[value]; ok {
			return v
		}
		v := strings.ToLower(strings.TrimSpace(value))
		lowercase[value] = v
		return v
	}
	languageKeys := make(map[string]string)
	artistKeys := make(map[string][]string)
	for i, track := range candidates {
		if track.Disliked || signals.DislikedTracks[track.ID] {
			continue
		}
		language, ok := languageKeys[track.Language]
		if !ok {
			language = domain.LanguageKey(track.Language)
			languageKeys[track.Language] = language
		}
		artist, genre := lower(track.Artist), lower(track.Genre)
		playCount := max(track.PlayCount, signals.TrackPlayCounts[track.ID])
		score := boundedCount(playCount, 2, 14)
		// Familiar tracks remain eligible when discovery is exhausted, but
		// fresh songs take priority in a continuous mix.
		score -= boundedCount(playCount, 4, 28)
		score -= boundedCount(max(track.SkipCount, signals.TrackSkipCounts[track.ID]), 4, 24)
		if track.Disliked || signals.DislikedTracks[track.ID] {
			score -= 100
		}
		// A collaboration can have several credits. Use the strongest matching
		// signal so extra credits do not multiply its score.
		plays, artistDislikes := artistPlays[artist], signals.DislikedArtists[artist]
		artistEarlySkips := signals.EarlyArtistSkips[artist]
		preferredArtist := preferredArtists[artist]
		var keys []string
		if len(track.Artists) > 0 || track.Artist != "" {
			var found bool
			keys, found = artistKeys[track.Artist]
			if !found || len(track.Artists) > 0 {
				keys = make([]string, 0, len(track.Artists)+2)
				for _, name := range domain.ArtistNames(track) {
					keys = append(keys, lower(name))
				}
				if len(track.Artists) == 0 {
					artistKeys[track.Artist] = keys
				}
			}
			for _, name := range keys {
				plays = max(plays, artistPlays[name])
				artistDislikes = max(artistDislikes, signals.DislikedArtists[name])
				artistEarlySkips = max(artistEarlySkips, signals.EarlyArtistSkips[name])
				preferredArtist = preferredArtist || preferredArtists[name]
			}
		}
		score -= boundedCount(artistDislikes, 8, 24)
		// Each point is one percent of the neutral relevance score (100).
		// Genre and artist penalties are deliberately smaller than the track's.
		score -= int(math.Round(
			18*min(2, max(0, signals.EarlyTrackSkips[track.ID])) +
				3*min(3, max(0, signals.EarlyGenreSkips[genre])) +
				min(3, max(0, artistEarlySkips)),
		))
		score -= boundedCount(signals.DislikedGenres[strings.TrimSpace(genre)], 2, 8)
		score -= boundedCount(signals.DislikedLanguages[strings.TrimSpace(language)], 1, 4)
		if track.Liked {
			score += 20
		}
		if preferredArtist {
			if signals.BalanceCurrentCredits {
				score += 2
			} else {
				score += 10
			}
		}
		if signals.BalanceCurrentCredits {
			score += boundedCount(plays, 1, 3)
		} else {
			score += boundedCount(plays, 2, 18)
		}
		if signals.PreferredGenres[genre] {
			score += 6
		}
		score += boundedCount(signals.GenrePlayCounts[genre], 2, 12)
		score += boundedCount(languagePlays[language], 3, 21)
		if signals.RecentlyPlayed[track.ID] || track.ID == signals.CurrentTrack {
			score -= 65
		}
		score += acousticSimilarity(track.AudioFeatures, signals.AudioProfile)
		entries = append(entries, entry{i, score, strings.ToLower(track.Title), keys})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].score == entries[j].score {
			if entries[i].title == entries[j].title {
				return entries[i].index < entries[j].index
			}
			return entries[i].title < entries[j].title
		}
		return entries[i].score > entries[j].score
	})
	// Choose from a bounded window of the strongest candidates. Penalize any
	// recently heard credit, including guests, so a prolific artist cannot
	// monopolize the queue. Keep the original score for explanations.
	ranked := make([]RankedTrack, 0, len(entries))
	var recent [4][]string
	weights := [4]int{36, 20, 12, 6}
	for len(entries) > 0 {
		best, bestScore := 0, -int(^uint(0)>>1)-1
		for i := 0; i < min(32, len(entries)); i++ {
			if entries[i].score < bestScore && bestScore-entries[i].score > 48 {
				break
			}
			penalty := 0
			for j, previous := range recent {
				if sharedCredit(entries[i].artists, previous) {
					penalty += weights[j]
				}
			}
			adjusted := entries[i].score - min(48, penalty)
			if adjusted > bestScore {
				best, bestScore = i, adjusted
			}
		}
		e := entries[best]
		ranked = append(ranked, RankedTrack{Track: candidates[e.index], Score: e.score})
		copy(recent[1:], recent[:len(recent)-1])
		recent[0] = e.artists
		copy(entries[1:best+1], entries[:best])
		entries = entries[1:]
	}
	if signals.BalanceCurrentCredits {
		return diversifyWave(filterDislikedArtists(ranked, signals))
	}
	return applyArtistFeedback(mixCurrentArtists(ranked, signals), signals)
}

func sharedCredit(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func acousticSimilarity(features, profile []float32) int {
	if len(features) != 128 || len(profile) != len(features) {
		return 0
	}
	var dot, left, right float64
	for i, feature := range features {
		a, b := float64(feature), float64(profile[i])
		if math.IsNaN(a) || math.IsNaN(b) || a < 0 || a > 1 || b < 0 || b > 1 {
			return 0
		}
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
	if count >= (limit+perPlay-1)/perPlay {
		return limit
	}
	return count * perPlay
}
