package model

import (
	"sort"
	"strings"

	"github.com/nanodevmc/caolis/core/domain"
)

// Artist ratings use normalized keys. Recover display names from the current
// list when available, retaining the key for artists without local tracks.
func favoriteArtists(ratings map[string]int, tracks []domain.Track, artist string) []string {
	names := make(map[string]string, len(ratings))
	for key, rating := range ratings {
		if rating == 1 && strings.TrimSpace(key) != "" {
			names[key] = key
		}
	}
	remember := func(name string) {
		key := strings.ToLower(strings.TrimSpace(name))
		if _, ok := names[key]; ok {
			names[key] = strings.TrimSpace(name)
		}
	}
	for _, track := range tracks {
		for _, name := range domain.ArtistNames(track) {
			remember(name)
		}
	}
	remember(artist)
	result := make([]string, 0, len(names))
	for _, name := range names {
		result = append(result, name)
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i]) < strings.ToLower(result[j])
	})
	return result
}

func (m *Model) refreshFavoriteArtists() {
	m.FavoriteArtists = favoriteArtists(m.Settings.SnapshotPreferences().ArtistRatings, m.Tracks, m.Artist)
}
