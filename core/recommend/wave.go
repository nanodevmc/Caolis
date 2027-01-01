package recommend

import (
	"math"
	"strings"

	"github.com/nanodevmc/caolis/core/domain"
)

// AdvanceWaveArtists keeps the original seeds throughout a wave.
func AdvanceWaveArtists(previous []string, current domain.Track) []string {
	if len(previous) > 0 {
		return append([]string(nil), previous...)
	}
	return domain.ArtistNames(current)
}

// mixCurrentArtists interleaves tracks by every credited performer on the
// current song. A liked or frequently played artist gets more turns, while
// other credits still get turns. Every second slot explores the wider mix.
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
		weight /= 1 + float64(min(max(0, signals.DislikedArtists[key]), 4))*0.75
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
	outsideEvery := 2
	for _, name := range names {
		if signals.DislikedArtists[strings.ToLower(name)] > 0 {
			outsideEvery = 2
			break
		}
	}
	for len(result) < min(64, len(ranked)) {
		selected := -1
		if len(result)%outsideEvery == outsideEvery-1 && outsideCursor < len(outside) {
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

// Keep a prolific artist from filling the front of the queue. Every credited
// performer counts, so collaborations also rotate into the wider catalog.
func diversifyWave(ranked []RankedTrack) []RankedTrack {
	remaining := append([]RankedTrack(nil), ranked...)
	result := make([]RankedTrack, 0, len(ranked))
	credits := make([][]string, len(remaining))
	for i := range remaining {
		credits[i] = domain.ArtistNames(remaining[i].Track)
	}
	var recent [][]string
	weights := [...]int{20, 14, 9, 6, 4, 3, 2, 2}
	// Reorder the part the listener will actually hear next. Keep the rest
	// in relevance order and diversify it again when the queue refreshes.
	for len(remaining) > 0 && len(result) < 128 {
		choice, best := 0, -int(^uint(0)>>1)-1
		for i := 0; i < min(48, len(remaining)); i++ {
			penalty := 0
			for j := 0; j < min(len(recent), len(weights)); j++ {
				if sharedCreditNames(credits[i], recent[j]) {
					penalty += weights[j]
				}
			}
			score := remaining[i].Score - min(penalty, 36)
			if score > best {
				choice, best = i, score
			}
		}
		result = append(result, remaining[choice])
		recent = append([][]string{credits[choice]}, recent...)
		recent = recent[:min(len(recent), len(weights))]
		remaining = append(remaining[:choice], remaining[choice+1:]...)
		credits = append(credits[:choice], credits[choice+1:]...)
	}
	return append(result, remaining...)
}

func sharedCreditNames(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if strings.EqualFold(x, y) {
				return true
			}
		}
	}
	return false
}
