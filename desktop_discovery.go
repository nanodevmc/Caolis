package main

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/online"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
)

// SearchOnlineSource lets the desktop show results as each provider finishes.
func (s *AppService) SearchOnlineSource(query, source string) ([]domain.Track, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	tracks, err := s.online.SearchSource(ctx, query, source)
	if err != nil {
		return nil, err
	}
	return s.registerOnline(tracks), nil
}

func (s *AppService) registerOnline(tracks []domain.Track) []domain.Track {
	settings := s.settings.Snapshot()
	liked := make(map[string]bool)
	for _, id := range settings.LikedTrackIDs {
		liked[id] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	order := make([]string, 0, len(tracks))
	registered := make([]domain.Track, 0, len(tracks))
	for _, track := range tracks {
		if !fullTrack(track) || track.ID == "" || track.StreamURL == "" {
			continue
		}
		track.Liked = liked[track.ID]
		track.AudioFeatures = settings.TrackFeatures[track.ID]
		stats := s.history.Stats(track.ID)
		track.Disliked = stats.Disliked
		track.PlayCount, track.SkipCount = stats.PlayCount, stats.SkipCount
		if safeProviderURL(track.ArtworkURL) {
			s.onlineArtwork[track.ID] = track.ArtworkURL
			track.ArtworkURL = "/online-art/" + track.ID
		} else {
			track.ArtworkURL = ""
		}
		registered = append(registered, track)
		s.onlineTracks[track.ID] = track
		order = append(order, track.ID)
	}
	s.onlineOrder = order
	return registered
}

// GetLikedTracks includes saved online metadata after an application restart.
func (s *AppService) GetLikedTracks() []domain.Track {
	ids := s.settings.Snapshot().LikedTrackIDs
	tracks := make([]domain.Track, 0, len(ids))
	for _, id := range ids {
		if track, ok := s.getTrack(id); ok {
			track.Liked = true
			tracks = append(tracks, track)
		}
	}
	sort.SliceStable(tracks, func(i, j int) bool { return strings.ToLower(tracks[i].Title) < strings.ToLower(tracks[j].Title) })
	return tracks
}

// PlaySelection preserves the displayed order across local and online results.
func (s *AppService) PlaySelection(id string, ids []string) (domain.Track, error) {
	selected, ok := s.getTrack(id)
	if !ok || !fullTrack(selected) {
		return domain.Track{}, errors.New("track is unavailable")
	}
	seen := make(map[string]bool, len(ids))
	tracks := make([]domain.Track, 0, len(ids)+1)
	for _, candidate := range ids {
		if track, found := s.getTrack(candidate); found && fullTrack(track) && !seen[candidate] {
			tracks = append(tracks, track)
			seen[candidate] = true
		}
	}
	if !seen[id] {
		tracks = append(tracks, selected)
	}
	if err := s.player.Replace(tracks, id); err != nil {
		return domain.Track{}, err
	}
	s.mu.Lock()
	if s.waveActive {
		s.player.SetOptions(false, s.player.Snapshot().Shuffle)
	}
	s.waveActive = false
	s.mu.Unlock()
	_ = s.history.RecordPlay(selected, time.Now())
	s.publish("player:track", selected)
	s.publish("player:state", s.player.Snapshot())
	return selected, nil
}

func (s *AppService) GetArtistInfo(name, language string) (*online.ArtistInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return s.online.LookupArtist(ctx, name, language)
}

func importedSignals(value string) profile.Bundle {
	var bundle profile.Bundle
	if value != "" {
		_ = json.Unmarshal([]byte(value), &bundle)
	}
	return bundle
}

func mergeCounts(target, source map[string]int) {
	for key, count := range source {
		if key != "" && count > 0 {
			target[strings.ToLower(key)] += count
		}
	}
}

// ImportProfileBundle authenticates the QR contents before changing any settings.
func (s *AppService) ImportProfileBundle(payload, code string) error {
	plain, err := profile.DecryptQR(strings.TrimSpace(payload), strings.TrimSpace(code))
	if err != nil {
		return err
	}
	bundle := importedSignals(plain)
	if err := s.settings.Update(func(settings *preferences.Settings) {
		settings.ImportedProfile = plain
		settings.ProfileName = bundle.ProfileName
		if len(bundle.AudioFeatures) == 128 {
			settings.AudioProfile = append([]float32(nil), bundle.AudioFeatures...)
			settings.AudioProfileSamples = 1
		}
	}); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

type ProfileStats struct {
	ArtistPlays   map[string]int `json:"artistPlays"`
	GenrePlays    map[string]int `json:"genrePlays"`
	LanguagePlays map[string]int `json:"languagePlays"`
}

func (s *AppService) GetProfileStats() ProfileStats {
	local := s.history.Signals(time.Now())
	imported := importedSignals(s.settings.Snapshot().ImportedProfile)
	mergeCounts(local.ArtistPlays, imported.ArtistPlays)
	mergeCounts(local.GenrePlays, imported.GenrePlays)
	mergeCounts(local.LanguagePlays, imported.LanguagePlays)
	return ProfileStats{local.ArtistPlays, local.GenrePlays, local.LanguagePlays}
}
