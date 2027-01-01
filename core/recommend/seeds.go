package recommend

import (
	"sort"
	"strings"

	"github.com/nanodevmc/caolis/core/domain"
)

// DiscoverySeeds keeps the current credits while rotating through the wider
// listening history. A fixed prefix otherwise queries the same artists forever.
func DiscoverySeeds(current domain.Track, anchors []string, tracks []domain.Track, plays map[string]int, ratings map[string]int, epoch string) []string {
	pool := WaveArtistSeeds(current, tracks, plays, 128)
	clean := CleanArtistRatings(ratings)
	var result []string
	seen := make(map[string]bool)
	add := func(name string) {
		key := artistKey(name)
		if key != "" && !seen[key] && clean[key] != -1 && len(result) < 8 {
			seen[key] = true
			result = append(result, name)
		}
	}
	for _, name := range domain.ArtistNames(current) {
		add(name)
	}
	for _, name := range anchors[:min(2, len(anchors))] {
		add(name)
	}
	if len(pool) == 0 {
		return result
	}
	start := int(feedbackHash("discovery", epoch) % uint64(len(pool)))
	for i := 0; i < len(pool); i++ {
		add(pool[(start+i)%len(pool)])
	}
	return result
}

// WaveArtistSeeds puts every current credit ahead of historical discovery.
func WaveArtistSeeds(current domain.Track, tracks []domain.Track, plays map[string]int, limit int) []string {
	if limit <= 0 {
		return nil
	}
	var result []string
	seen := make(map[string]bool)
	add := func(name string) {
		key := strings.ToLower(strings.TrimSpace(name))
		if key != "" && !seen[key] && len(result) < limit {
			seen[key] = true
			result = append(result, strings.TrimSpace(name))
		}
	}
	for _, name := range domain.ArtistNames(current) {
		add(name)
	}
	history := make([]string, 0, len(plays))
	for name, count := range plays {
		if count > 0 {
			history = append(history, name)
		}
	}
	sort.Slice(history, func(i, j int) bool {
		if plays[history[i]] == plays[history[j]] {
			return history[i] < history[j]
		}
		return plays[history[i]] > plays[history[j]]
	})
	for _, credit := range history {
		for _, name := range domain.ArtistNames(domain.Track{Artist: credit}) {
			add(name)
		}
	}
	for _, name := range ArtistSeeds(tracks, plays, limit) {
		add(name)
	}
	return result
}

// ArtistSeeds includes guest credits so discovery can find their solo tracks.
func ArtistSeeds(tracks []domain.Track, plays map[string]int, limit int) []string {
	if limit <= 0 {
		return nil
	}
	seen := make(map[string]bool)
	seeds := make([]string, 0, limit)
	add := func(name string) {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if key != "" && !seen[key] && len(seeds) < limit {
			seen[key] = true
			seeds = append(seeds, name)
		}
	}
	if len(tracks) > 0 {
		if names := domain.ArtistNames(tracks[0]); len(names) > 0 {
			add(names[0])
		}
	}
	for _, track := range tracks[:min(128, len(tracks))] {
		names := domain.ArtistNames(track)
		for _, name := range names[min(1, len(names)):] {
			add(name)
		}
	}
	for _, track := range tracks[:min(128, len(tracks))] {
		for _, name := range domain.ArtistNames(track) {
			add(name)
		}
	}
	keys := make([]string, 0, len(plays))
	for name, count := range plays {
		if count > 0 {
			keys = append(keys, name)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if plays[keys[i]] == plays[keys[j]] {
			return keys[i] < keys[j]
		}
		return plays[keys[i]] > plays[keys[j]]
	})
	for _, credit := range keys {
		for _, name := range domain.ArtistNames(domain.Track{Artist: credit}) {
			add(name)
		}
	}
	return seeds
}

// MergeCandidates keeps a local copy when the same song also appears online.
func MergeCandidates(local, discovered []domain.Track) []domain.Track {
	if len(discovered) == 0 {
		return local
	}
	result := make([]domain.Track, 0, len(local)+len(discovered))
	ids, songs := make(map[string]bool), make(map[string]bool)
	artists := make(map[string]string)
	for _, list := range [][]domain.Track{local, discovered} {
		for _, track := range list {
			artist, cached := artists[track.Artist]
			if !cached || len(track.Artists) > 0 {
				if names := domain.ArtistNames(track); len(names) > 0 {
					artist = strings.ToLower(names[0])
				}
				if len(track.Artists) == 0 {
					artists[track.Artist] = artist
				}
			}
			song := strings.ToLower(domain.TrackSearchTitle(track.Title)) + "|" + artist
			if track.ID == "" || ids[track.ID] || song != "|" && songs[song] {
				continue
			}
			ids[track.ID], songs[song] = true, true
			result = append(result, track)
		}
	}
	return result
}
