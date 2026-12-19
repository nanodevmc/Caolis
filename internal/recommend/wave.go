package recommend

import (
	"math"
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
)

// AdvanceWaveArtists keeps a collaboration together while its members take
// turns. A new collaboration or an unrelated solo track starts a new mix.
func AdvanceWaveArtists(previous []string, current domain.Track) []string {
	names := domain.ArtistNames(current)
	if len(names) == 1 {
		for _, name := range previous {
			if strings.EqualFold(name, names[0]) {
				return append([]string(nil), previous...)
			}
		}
	}
	return names
}

// mixCurrentArtists interleaves tracks by every credited performer on the
// current song. A liked or frequently played artist gets more turns, while
// other credits still get turns. Every fourth slot can explore the wider mix.
func mixCurrentArtists(ranked []RankedTrack, signals Signals) []RankedTrack {
	if len(ranked) < 2 || len(signals.CurrentArtists) == 0 {
		return ranked
	}
	names := domain.ArtistNames(domain.Track{Artists: signals.CurrentArtists})
	if len(names) == 0 {
		return ranked
	}
	type group struct {
		weight float64
		served int
		items  []int
		cursor int
	}
	groups := make([]group, len(names))
	index := make(map[string]int, len(names))
	plays := make(map[string]int)
	for credit, count := range signals.ArtistPlayCounts {
		for _, name := range domain.ArtistNames(domain.Track{Artist: credit}) {
			plays[strings.ToLower(name)] += max(0, count)
		}
	}
	preferred := make(map[string]bool)
	for credit, value := range signals.PreferredArtists {
		if value {
			for _, name := range domain.ArtistNames(domain.Track{Artist: credit}) {
				preferred[strings.ToLower(name)] = true
			}
		}
	}
	for i, name := range names {
		key := strings.ToLower(name)
		index[key] = i
		weight := 1 + math.Min(1.2, math.Log1p(float64(plays[key]))/3)
		if preferred[key] {
			weight += 0.75
		}
		weight -= math.Min(0.75, float64(max(0, signals.DislikedArtists[key]))*0.25)
		groups[i].weight = math.Max(0.25, weight)
	}
	var outside []int
	credits := make([][]int, len(ranked))
	for i, entry := range ranked {
		if entry.Track.ID == signals.CurrentTrack {
			continue
		}
		for _, name := range domain.ArtistNames(entry.Track) {
			if g, ok := index[strings.ToLower(name)]; ok {
				credits[i] = append(credits[i], g)
				groups[g].items = append(groups[g].items, i)
			}
		}
		if len(credits[i]) == 0 {
			outside = append(outside, i)
		}
	}
	used := make([]bool, len(ranked))
	result := make([]RankedTrack, 0, len(ranked))
	outsideCursor := 0
	for len(result) < min(64, len(ranked)) {
		selected := -1
		if len(result)%4 == 3 && outsideCursor < len(outside) {
			selected = outside[outsideCursor]
			outsideCursor++
		} else {
			bestTurn := math.Inf(1)
			for i := range groups {
				g := &groups[i]
				for g.cursor < len(g.items) && used[g.items[g.cursor]] {
					g.cursor++
				}
				if g.cursor == len(g.items) {
					continue
				}
				candidate := g.items[g.cursor]
				turn := float64(g.served) / g.weight
				if turn < bestTurn || turn == bestTurn && (selected < 0 || candidate < selected) {
					selected, bestTurn = candidate, turn
				}
			}
			if selected < 0 && outsideCursor < len(outside) {
				selected = outside[outsideCursor]
				outsideCursor++
			}
		}
		if selected < 0 {
			break
		}
		used[selected] = true
		result = append(result, ranked[selected])
		for _, g := range credits[selected] {
			groups[g].served++
		}
	}
	for i, entry := range ranked {
		if !used[i] {
			result = append(result, entry)
		}
	}
	return result
}
