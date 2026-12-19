package main

import (
	"context"
	"strings"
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
	if m.closing {
		return
	}
	signals := m.profileSignals(m.settings.SnapshotPreferences())
	current := m.activeTrack
	if m.wave && len(m.waveArtists) > 0 {
		current.Artists = m.waveArtists
	}
	seeds := recommend.WaveArtistSeeds(current, m.rankedTracks, signals.ArtistPlays, 20)
	// With no playing song, keep discovery focused on a small set of seeds.
	if !m.hasActive {
		seeds = seeds[:min(5, len(seeds))]
	} else if count := len(domain.ArtistNames(current)); len(seeds) > max(5, count) {
		seeds = seeds[:max(5, count)]
	}
	if len(seeds) == 0 {
		return
	}
	key := strings.ToLower(strings.Join(seeds, "\x00"))
	if key == m.discoveryKey && (m.discoveryCancel != nil || time.Since(m.discoveryAt) < 15*time.Minute) {
		return
	}
	if m.discoveryCancel != nil {
		m.discoveryCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	m.discoveryID++
	id := m.discoveryID
	m.discoveryCancel, m.discoveryAt, m.discoveryKey = cancel, time.Now(), key
	go func() {
		tracks := m.remote.DiscoverArtists(ctx, seeds)
		cancel()
		m.post(func() {
			if id != m.discoveryID {
				return
			}
			m.discoveryCancel = nil
			if m.closing || len(tracks) == 0 {
				return
			}
			m.discovered = recommend.MergeCandidates(tracks, m.discovered)
			m.discovered = m.discovered[:min(1000, len(m.discovered))]
			m.discoveryRevision++
			if m.page == "home" || m.page == "wave" || m.wave {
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
	visible := m.page == "home" || m.page == "wave"
	current := m.activeTrack
	if m.wave && len(m.waveArtists) > 0 {
		current.Artists = m.waveArtists
	}
	if m.rankedTracks != nil && m.rankKey == key && time.Since(m.rankedAt) < time.Minute {
		if visible {
			m.tracks = m.rankedTracks
		}
		m.updateWaveRecommendations(key, m.rankedTracks)
		return
	}
	if m.local.Len() <= 1000 {
		m.rankedTracks = m.buildRecommendations(current, m.discovered)
		m.rankKey = key
		m.rankedAt = time.Now()
		if visible {
			m.tracks = m.rankedTracks
		}
		m.updateWaveRecommendations(key, m.rankedTracks)
		return
	}
	// Retain the previous recommendation list while the new one is computed.
	if visible {
		m.tracks = m.rankedTracks
	}
	if m.rankPending || m.closing {
		return
	}
	m.rankPending = true
	discovered := m.discovered
	go func() {
		tracks := m.buildRecommendations(current, discovered)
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
	if !m.wave || m.waveRankKey == key {
		return
	}
	if m.queue.Status().CurrentID == "" {
		return
	}
	m.queue.UpdateWaveUpcoming(tracks)
	m.waveRankKey = key
}

// Stores publish immutable snapshots. This method may run on a worker.
func (m *model) buildRecommendations(current domain.Track, discovered []domain.Track) []domain.Track {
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
		CurrentTrack: current.ID, CurrentArtists: domain.ArtistNames(current), AudioProfile: cfg.AudioProfile,
	}.WithDislikes(s.Disliked))
	tracks := make([]domain.Track, len(ranked))
	for i, r := range ranked {
		tracks[i] = r.Track
	}
	return tracks
}
