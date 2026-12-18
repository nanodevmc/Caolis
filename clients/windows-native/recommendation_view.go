package main

import (
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/recommend"
)

type recommendationKey struct {
	catalog, settings, listening uint64
	current                      string
}

func (m *model) recommendationKey() recommendationKey {
	return recommendationKey{m.local.Revision(), m.settings.Revision(), m.stats.Revision(), m.queue.Status().CurrentID}
}

// Small libraries can be ranked immediately. Large libraries are ranked on a
// worker, with only the newest result published to the UI thread.
func (m *model) refreshRecommendations() {
	key := m.recommendationKey()
	if m.rankedTracks != nil && m.rankKey == key && time.Since(m.rankedAt) < time.Minute {
		m.tracks = m.rankedTracks
		return
	}
	if m.local.Len() <= 1000 {
		m.rankedTracks = m.buildRecommendations(key.current)
		m.rankKey = key
		m.rankedAt = time.Now()
		m.tracks = m.rankedTracks
		return
	}
	// Retain the previous recommendation list while the new one is computed.
	m.tracks = m.rankedTracks
	if m.rankPending || m.closing {
		return
	}
	m.rankPending = true
	go func() {
		tracks := m.buildRecommendations(key.current)
		m.post(func() {
			m.rankPending = false
			if m.closing {
				return
			}
			visible := m.page == "home" || m.page == "wave"
			if key != m.recommendationKey() {
				if visible {
					m.refreshRecommendations()
					m.changed()
				}
				return
			}
			m.rankedTracks, m.rankKey, m.rankedAt = tracks, key, time.Now()
			if visible {
				m.tracks = tracks
				m.changed()
			}
		})
	}()
}

// Stores publish immutable snapshots. This method may run on a worker.
func (m *model) buildRecommendations(current string) []domain.Track {
	all := m.local.All()
	cfg := m.settings.SnapshotForRanking()
	disliked := m.stats.DislikedIDs()
	liked := make(map[string]bool, len(cfg.LikedTrackIDs))
	for _, id := range cfg.LikedTrackIDs {
		liked[id] = true
	}
	for i := range all {
		id := all[i].ID
		all[i].Liked = liked[id]
		all[i].Disliked = disliked[id]
		all[i].AudioFeatures = cfg.TrackFeatures[id]
	}
	s := m.profileSignals(cfg)
	artists, genres := m.profilePreferences(cfg)
	ranked := recommend.Rank(all, recommend.Signals{
		PreferredArtists: artists, PreferredGenres: genres,
		ArtistPlayCounts: s.ArtistPlays, GenrePlayCounts: s.GenrePlays, LanguagePlayCounts: s.LanguagePlays,
		TrackPlayCounts: s.TrackPlays, TrackSkipCounts: s.TrackSkips, RecentlyPlayed: s.RecentTracks,
		CurrentTrack: current, AudioProfile: cfg.AudioProfile,
	}.WithDislikes(s.Disliked))
	tracks := make([]domain.Track, len(ranked))
	for i, r := range ranked {
		tracks[i] = r.Track
	}
	return tracks
}
