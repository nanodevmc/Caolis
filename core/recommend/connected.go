package recommend

import "github.com/nanodevmc/caolis/core/domain"

// ConnectedDiscoveries admits artists from the library or listening history,
// plus direct collaborators of those artists. It never follows a chain of
// collaborators indefinitely.
func ConnectedDiscoveries(local, discovered []domain.Track, plays map[string]int) []domain.Track {
	known := make(map[string]bool)
	add := func(names []string) {
		for _, name := range names {
			if key := artistKey(name); key != "" {
				known[key] = true
			}
		}
	}
	for _, track := range local {
		add(domain.ArtistNames(track))
	}
	for credit, count := range plays {
		if count > 0 {
			add(domain.ArtistNames(domain.Track{Artist: credit}))
		}
	}
	matches := func(track domain.Track, artists map[string]bool) bool {
		for _, name := range domain.ArtistNames(track) {
			if artists[artistKey(name)] {
				return true
			}
		}
		return false
	}
	allowed := make(map[string]bool, len(known))
	for key := range known {
		allowed[key] = true
	}
	for _, track := range discovered {
		if track.ExplorationOnly {
			continue
		}
		if matches(track, known) {
			for _, name := range domain.ArtistNames(track) {
				allowed[artistKey(name)] = true
			}
		}
	}
	result := make([]domain.Track, 0, len(discovered))
	for _, track := range discovered {
		if !track.ExplorationOnly && matches(track, allowed) {
			result = append(result, track)
		}
	}
	return result
}
