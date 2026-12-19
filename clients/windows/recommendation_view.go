package main

import (
	"context"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/recommend"
)

type recommendationKey struct {
	catalog, settings, listening, discovery uint64
	current                                 string
}

func (m *model) recommendationKey() recommendationKey {
	return recommendationKey{m.local.Revision(), m.settings.Revision(), m.stats.Revision(), m.discoveryRevision, m.queue.Status().CurrentID}
}

// Fetch a small set of artist samples only when My Wave is opened.
func (m *model) discoverRecommendations() {
	if m.closing || m.discoveryCancel != nil || time.Since(m.discoveryAt) < 15*time.Minute {
		return
	}
	signals := m.profileSignals(m.settings.SnapshotPreferences())
	seeds := recommend.ArtistSeeds(m.rankedTracks, signals.ArtistPlays, 5)
	if len(seeds) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	m.discoveryCancel, m.discoveryAt = cancel, time.Now()
	go func() {
		tracks := m.remote.DiscoverArtists(ctx, seeds)
		cancel()
		m.post(func() {
			m.discoveryCancel = nil
			if m.closing || len(tracks) == 0 {
				return
			}
			m.discovered = tracks
			m.discoveryRevision++
			if m.page == "home" || m.page == "wave" {
				m.refreshRecommendations()
				m.changed()
			}
		})
	}()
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
		m.rankedTracks = m.buildRecommendations(key.current, m.discovered)
		m.rankKey = key
		m.rankedAt = time.Now()
		m.tracks = m.rankedTracks
		m.updateWaveRecommendations(key, m.rankedTracks)
		return
	}
	// Retain the previous recommendation list while the new one is computed.
	m.tracks = m.rankedTracks
	if m.rankPending || m.closing {
		return
	}
	m.rankPending = true
	discovered := m.discovered
	go func() {
		tracks := m.buildRecommendations(key.current, discovered)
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
			m.updateWaveRecommendations(key, tracks)
			if visible {
				m.tracks = tracks
				m.changed()
			}
		})
	}()
}

func (m *model) updateWaveRecommendations(key recommendationKey, tracks []domain.Track) {
	if !m.wave || key.discovery == 0 || m.waveDiscoveryRevision == key.discovery {
		return
	}
	if m.queue.Status().CurrentID == "" {
		return
	}
	m.queue.UpdateWaveUpcoming(tracks)
	m.waveDiscoveryRevision = key.discovery
}

// Stores publish immutable snapshots. This method may run on a worker.
func (m *model) buildRecommendations(current string, discovered []domain.Track) []domain.Track {
	all := recommend.MergeCandidates(m.local.All(), discovered)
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
	playable := all[:0]
	for _, track := range all {
		if !track.Disliked {
			playable = append(playable, track)
		}
	}
	ranked := recommend.Rank(playable, recommend.Signals{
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
