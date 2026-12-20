package model

import (
	"strings"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/preferences"
)

func (m *Model) RateArtist(name string, rating int) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || utf8.RuneCountInString(key) > 100 || (rating != 1 && rating != -1) {
		return
	}
	m.WriteSetting(func(s *preferences.Settings) {
		if s.ArtistRatings == nil {
			s.ArtistRatings = make(map[string]int)
		}
		if s.ArtistRatings[key] == rating {
			delete(s.ArtistRatings, key)
		} else {
			if _, exists := s.ArtistRatings[key]; !exists && len(s.ArtistRatings) >= 256 {
				return
			}
			s.ArtistRatings[key] = rating
		}
	}, func(err error) {
		if err != nil {
			m.Fail(err)
			return
		}
		if m.Wave {
			m.refreshRecommendations()
			m.discoverRecommendations()
		}
		m.RefreshTracks()
		m.Changed()
	})
}
