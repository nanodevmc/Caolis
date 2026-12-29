package recommend

import (
	"hash/fnv"
	"sort"
	"strings"

	"github.com/nanodevmc/caolis/core/domain"
)

func artistKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// CleanArtistRatings accepts only explicit likes and dislikes.
func CleanArtistRatings(ratings map[string]int) map[string]int {
	result := make(map[string]int)
	keys := make([]string, 0, len(ratings))
	for name := range ratings {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		key := artistKey(name)
		if key != "" && len([]rune(key)) <= 100 && (ratings[name] == 1 || ratings[name] == -1) && len(result) < 256 {
			result[key] = ratings[name]
		}
	}
	return result
}

func feedbackHash(parts ...string) uint64 {
	h := fnv.New64a()
	for _, part := range parts {
		_, _ = h.Write([]byte(part))
		_, _ = h.Write([]byte{0})
	}
	// Mix the high and low bits before taking a bucket.
	x := h.Sum64()
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	return x
}

// spreadLiked gives each liked artist a turn, even when their catalogs differ
// in size. Collaboration tracks count as a turn for every credited artist.
func spreadLiked(tracks []RankedTrack, ratings map[string]int, current string, preferScore bool) []RankedTrack {
	sort.SliceStable(tracks, func(i, j int) bool {
		if preferScore && tracks[i].Score != tracks[j].Score {
			return tracks[i].Score > tracks[j].Score
		}
		return feedbackHash(current, tracks[i].Track.ID) < feedbackHash(current, tracks[j].Track.ID)
	})
	type group struct {
		name   string
		items  []int
		cursor int
	}
	groups := make(map[string]*group)
	for i, entry := range tracks {
		for _, artist := range domain.ArtistNames(entry.Track) {
			key := artistKey(artist)
			if ratings[key] != 1 {
				continue
			}
			if groups[key] == nil {
				groups[key] = &group{name: key}
			}
			groups[key].items = append(groups[key].items, i)
		}
	}
	active := make([]*group, 0, len(groups))
	for _, g := range groups {
		active = append(active, g)
	}
	sort.Slice(active, func(i, j int) bool {
		a, b := feedbackHash(current, active[i].name), feedbackHash(current, active[j].name)
		if a == b {
			return active[i].name < active[j].name
		}
		return a < b
	})
	used := make([]bool, len(tracks))
	result := make([]RankedTrack, 0, len(tracks))
	for len(active) > 0 {
		next := active[:0]
		for _, g := range active {
			for g.cursor < len(g.items) && used[g.items[g.cursor]] {
				g.cursor++
			}
			if g.cursor == len(g.items) {
				continue
			}
			i := g.items[g.cursor]
			g.cursor++
			used[i] = true
			result = append(result, tracks[i])
			next = append(next, g)
		}
		active = next
	}
	return result
}

// applyArtistFeedback samples disliked artists at 25% and reserves roughly
// every fourth available slot for explicitly liked artists. Selection is
// stable for the current queue and changes as the current track changes.
func applyArtistFeedback(ranked []RankedTrack, signals Signals) []RankedTrack {
	ratings := CleanArtistRatings(signals.ArtistRatings)
	if len(ratings) == 0 {
		return ranked
	}
	var liked, other, current []RankedTrack
	for _, item := range ranked {
		if signals.CurrentTrack != "" && item.Track.ID == signals.CurrentTrack {
			current = append(current, item)
			continue
		}
		positive, negative := false, false
		for _, name := range domain.ArtistNames(item.Track) {
			switch ratings[artistKey(name)] {
			case 1:
				positive = true
			case -1:
				negative = true
			}
		}
		if negative && feedbackHash("dislike", item.Track.ID)%4 != 0 {
			continue
		}
		if positive && !negative {
			liked = append(liked, item)
		} else {
			other = append(other, item)
		}
	}
	liked = spreadLiked(liked, ratings, signals.CurrentTrack, signals.BalanceCurrentCredits)
	result := make([]RankedTrack, 0, len(liked)+len(other))
	// Ranking runs again after each track. Rotate the first liked slot so
	// refreshing the queue cannot postpone it indefinitely.
	offset := int(feedbackHash("slot", signals.CurrentTrack) % 4)
	for len(liked) > 0 || len(other) > 0 {
		if len(liked) > 0 && ((len(result)+offset)%4 == 3 || len(other) == 0) {
			result = append(result, liked[0])
			liked = liked[1:]
		} else if len(other) > 0 {
			result = append(result, other[0])
			other = other[1:]
		}
	}
	return append(result, current...)
}

// Wave uses artist feedback as a gentle score signal. An explicit dislike
// still excludes three quarters of that artist's catalog.
func filterDislikedArtists(ranked []RankedTrack, signals Signals) []RankedTrack {
	ratings := CleanArtistRatings(signals.ArtistRatings)
	result := make([]RankedTrack, 0, len(ranked))
	for _, item := range ranked {
		negative := false
		for _, name := range domain.ArtistNames(item.Track) {
			negative = negative || ratings[artistKey(name)] == -1
		}
		if !negative || feedbackHash("dislike", item.Track.ID)%4 == 0 {
			result = append(result, item)
		}
	}
	return result
}

// DiscoveryArtists preserves the first seeds before adding liked artists.
func DiscoveryArtists(seeds []string, ratings map[string]int, limit int) []string {
	if limit <= 0 {
		return nil
	}
	var result []string
	seen := make(map[string]bool)
	add := func(name string) {
		key := artistKey(name)
		if key != "" && !seen[key] && len(result) < limit {
			seen[key] = true
			result = append(result, name)
		}
	}
	for _, name := range seeds[:min(3, len(seeds))] {
		add(name)
	}
	clean := CleanArtistRatings(ratings)
	var liked []string
	for name, rating := range clean {
		if rating == 1 {
			liked = append(liked, name)
		}
	}
	sort.Strings(liked)
	for _, name := range liked {
		add(name)
	}
	for _, name := range seeds {
		add(name)
	}
	return result
}
