package model

import (
	"context"
	"strings"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/core/recommend"
)

type recommendationKey struct {
	catalog, settings, listening, discovery uint64
	current                                 string
	waveArtists                             string
}

func (m *Model) recommendationKey() recommendationKey {
	return recommendationKey{m.Local.Revision(), m.Settings.Revision(), m.Stats.Revision(), m.discoveryRevision, m.Queue.Status().CurrentID, strings.Join(m.WaveArtists, "\x00")}
}

// Fetch a small set of artist samples only when My Wave is opened.
func (m *Model) discoverRecommendations() {
	if m.Closing {
		return
	}
	signals := m.ProfileSignals(m.Settings.SnapshotPreferences())
	current := m.ActiveTrack
	if m.Wave && len(m.WaveArtists) > 0 {
		current.Artists = m.WaveArtists
	}
	seeds := recommend.WaveArtistSeeds(current, m.rankedTracks, signals.ArtistPlays, 20)
	// Follow more than the first few familiar artists so guest credits and
	// newer discoveries can enter the mix.
	if !m.HasActive {
		seeds = seeds[:min(10, len(seeds))]
	} else if count := len(domain.ArtistNames(current)); len(seeds) > max(12, count) {
		seeds = seeds[:max(12, count)]
	}
	ratings := m.Settings.SnapshotPreferences().ArtistRatings
	limit := max(12, len(domain.ArtistNames(current)))
	for _, rating := range ratings {
		if rating == 1 {
			limit++
		}
	}
	seeds = recommend.DiscoveryArtists(seeds, ratings, min(20, limit))
	if len(seeds) == 0 {
		return
	}
	key := strings.ToLower(strings.Join(seeds, "\x00"))
	if key == m.discoveryKey && (m.DiscoveryCancel != nil || time.Since(m.discoveryAt) < 15*time.Minute) {
		return
	}
	if m.DiscoveryCancel != nil {
		m.DiscoveryCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	m.discoveryID++
	id := m.discoveryID
	m.DiscoveryCancel, m.discoveryAt, m.discoveryKey = cancel, time.Now(), key
	go func() {
		tracks := m.Remote.DiscoverArtists(ctx, seeds)
		cancel()
		m.Post(func() {
			if id != m.discoveryID {
				return
			}
			m.DiscoveryCancel = nil
			if m.Closing || len(tracks) == 0 {
				return
			}
			m.discovered = recommend.MergeCandidates(tracks, m.discovered)
			m.discovered = m.discovered[:min(1000, len(m.discovered))]
			m.discoveryRevision++
			if m.Page == "home" || m.Page == "wave" || m.Wave {
				m.refreshRecommendations()
				m.Changed()
			}
		})
	}()
}

// Small libraries can be ranked immediately. Large libraries are ranked on a
// worker, with only the newest result published to the UI thread.
func (m *Model) refreshRecommendations() {
	key := m.recommendationKey()
	visible := m.Page == "home" || m.Page == "wave"
	current := m.ActiveTrack
	if m.Wave && len(m.WaveArtists) > 0 {
		current.Artists = m.WaveArtists
	}
	if m.rankedTracks != nil && m.rankKey == key && time.Since(m.rankedAt) < time.Minute {
		if visible {
			m.Tracks = m.rankedTracks
		}
		m.updateWaveRecommendations(key, m.rankedTracks)
		return
	}
	if m.Local.Len() <= 1000 {
		m.rankedTracks = m.buildRecommendations(current, m.discovered)
		m.rankKey = key
		m.rankedAt = time.Now()
		if visible {
			m.Tracks = m.rankedTracks
		}
		m.updateWaveRecommendations(key, m.rankedTracks)
		return
	}
	// Retain the previous recommendation list while the new one is computed.
	if visible {
		m.Tracks = m.rankedTracks
	}
	if m.RankPending || m.Closing {
		return
	}
	m.RankPending = true
	discovered := m.discovered
	go func() {
		tracks := m.buildRecommendations(current, discovered)
		m.Post(func() {
			m.RankPending = false
			if m.Closing {
				return
			}
			visible := m.Page == "home" || m.Page == "wave"
			if key != m.recommendationKey() {
				if visible {
					m.refreshRecommendations()
					m.Changed()
				}
				return
			}
			m.rankedTracks, m.rankKey, m.rankedAt = tracks, key, time.Now()
			m.updateWaveRecommendations(key, tracks)
			if visible {
				m.Tracks = tracks
				m.Changed()
			}
		})
	}()
}

func (m *Model) updateWaveRecommendations(key recommendationKey, tracks []domain.Track) {
	if !m.Wave || m.waveRankKey == key {
		return
	}
	if m.Queue.Status().CurrentID == "" {
		return
	}
	m.Queue.UpdateWaveUpcoming(tracks)
	m.RefreshPrefetch()
	m.waveRankKey = key
}

// Stores publish immutable snapshots. This method may run on a worker.
func (m *Model) buildRecommendations(current domain.Track, discovered []domain.Track) []domain.Track {
	all := recommend.MergeCandidates(m.Local.All(), discovered)
	cfg := m.Settings.SnapshotForRanking()
	disliked := m.Stats.DislikedIDs()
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
	s := m.ProfileSignals(cfg)
	artists, genres := m.profilePreferences(cfg)
	playable := all[:0]
	for _, track := range all {
		if !track.Disliked {
			playable = append(playable, track)
		}
	}
	ranked := recommend.Rank(playable, recommend.Signals{
		BalanceCurrentCredits: true,
		EarlyTrackSkips:       s.EarlyTrackSkips, EarlyGenreSkips: s.EarlyGenreSkips,
		EarlyArtistSkips: s.EarlyArtistSkips,
		ArtistRatings:    cfg.ArtistRatings, PreferredArtists: artists, PreferredGenres: genres,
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
