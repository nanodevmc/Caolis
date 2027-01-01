package listening

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
)

type TrackStats struct {
	ExplorationPlays int            `json:"explorationPlays,omitempty"`
	EarlySkipWeight  float64        `json:"earlySkipWeight,omitempty"`
	Artist           string         `json:"artist,omitempty"`
	Artists          []string       `json:"artists,omitempty"`
	Genre            string         `json:"genre,omitempty"`
	Language         string         `json:"language,omitempty"`
	PlayCount        int            `json:"playCount"`
	SkipCount        int            `json:"skipCount"`
	Disliked         bool           `json:"disliked,omitempty"`
	LastPlayed       time.Time      `json:"lastPlayed,omitempty"`
	MonthlyPlays     map[string]int `json:"monthlyPlays,omitempty"`
}

type Signals struct {
	EarlyTrackSkips  map[string]float64
	EarlyGenreSkips  map[string]float64
	EarlyArtistSkips map[string]float64
	ArtistPlays      map[string]int
	GenrePlays       map[string]int
	LanguagePlays    map[string]int
	TrackPlays       map[string]int
	TrackSkips       map[string]int
	RecentTracks     map[string]bool
	Disliked         []domain.Track
}

type Store struct {
	mu       sync.RWMutex
	writeMu  sync.Mutex
	path     string
	tracks   map[string]TrackStats // immutable after publication
	revision uint64
}

func (s *Store) Revision() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.revision
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, tracks: make(map[string]TrackStats)}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &s.tracks); err != nil {
		return nil, err
	}
	if s.tracks == nil {
		s.tracks = make(map[string]TrackStats)
	}
	return s, nil
}

func (s *Store) RecordPlay(track domain.Track, at time.Time) error {
	return s.update(track, func(stats *TrackStats) {
		stats.PlayCount++
		if track.ExplorationOnly {
			stats.ExplorationPlays++
		}
		stats.LastPlayed = at
		// Published snapshots are immutable. Copy the nested map before updating it.
		months := make(map[string]int, len(stats.MonthlyPlays)+1)
		for month, count := range stats.MonthlyPlays {
			months[month] = count
		}
		months[at.Format("2006-01")]++
		if len(months) > 24 {
			oldest := ""
			for month := range months {
				if oldest == "" || month < oldest {
					oldest = month
				}
			}
			delete(months, oldest)
		}
		stats.MonthlyPlays = months
	})
}

func (s *Store) RecordSkip(track domain.Track) error {
	return s.update(track, func(stats *TrackStats) { stats.SkipCount++ })
}

func (s *Store) RecordEarlySkip(track domain.Track, weight float64) error {
	if !(weight > 0 && weight <= 1) {
		return nil
	}
	return s.update(track, func(stats *TrackStats) {
		stats.EarlySkipWeight = min(4, stats.EarlySkipWeight+weight)
	})
}

// SetDisliked changes explicit feedback without altering listening history.
func (s *Store) SetDisliked(track domain.Track, disliked bool) error {
	return s.update(track, func(stats *TrackStats) { stats.Disliked = disliked })
}

// ToggleDisliked applies repeated feedback in the same order as other updates.
func (s *Store) ToggleDisliked(track domain.Track) error {
	return s.update(track, func(stats *TrackStats) { stats.Disliked = !stats.Disliked })
}

func (s *Store) Stats(trackID string) TrackStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stats := s.tracks[trackID]
	if stats.MonthlyPlays != nil {
		copy := make(map[string]int, len(stats.MonthlyPlays))
		for month, count := range stats.MonthlyPlays {
			copy[month] = count
		}
		stats.MonthlyPlays = copy
	}
	return stats
}

func (s *Store) IsDisliked(trackID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tracks[trackID].Disliked
}

type MonthSummary struct {
	Month              string
	Plays, Tracks      int
	Artists, Languages map[string]int
}

// MonthlySummaries includes only plays recorded with a timestamped history.
func (s *Store) MonthlySummaries() []MonthSummary {
	s.mu.RLock()
	tracks := s.tracks
	s.mu.RUnlock()
	months := make(map[string]*MonthSummary)
	for _, stats := range tracks {
		for month, count := range stats.MonthlyPlays {
			if count <= 0 {
				continue
			}
			m := months[month]
			if m == nil {
				m = &MonthSummary{Month: month, Artists: map[string]int{}, Languages: map[string]int{}}
				months[month] = m
			}
			m.Plays += count
			m.Tracks++
			for _, artist := range domain.ArtistNames(domain.Track{Artist: stats.Artist, Artists: stats.Artists}) {
				m.Artists[key(artist)] += count
			}
			if language := domain.LanguageKey(stats.Language); language != "" {
				m.Languages[language] += count
			}
		}
	}
	result := make([]MonthSummary, 0, len(months))
	for _, month := range months {
		result = append(result, *month)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Month > result[j].Month })
	return result
}

func (s *Store) DislikedIDs() map[string]bool {
	s.mu.RLock()
	tracks := s.tracks
	s.mu.RUnlock()
	result := make(map[string]bool)
	for id, stats := range tracks {
		if stats.Disliked {
			result[id] = true
		}
	}
	return result
}

func (s *Store) Signals(now time.Time) Signals {
	s.mu.RLock()
	tracks := s.tracks
	s.mu.RUnlock()
	result := Signals{
		EarlyTrackSkips:  make(map[string]float64),
		EarlyGenreSkips:  make(map[string]float64),
		EarlyArtistSkips: make(map[string]float64),
		ArtistPlays:      make(map[string]int),
		GenrePlays:       make(map[string]int),
		LanguagePlays:    make(map[string]int),
		TrackPlays:       make(map[string]int),
		TrackSkips:       make(map[string]int),
		RecentTracks:     make(map[string]bool),
	}
	for id, stats := range tracks {
		if weight := stats.EarlySkipWeight; weight > 0 && weight <= 4 {
			result.EarlyTrackSkips[id] = weight
			if genre := key(stats.Genre); genre != "" {
				result.EarlyGenreSkips[genre] += weight
			}
			for _, artist := range domain.ArtistNames(domain.Track{Artist: stats.Artist, Artists: stats.Artists}) {
				result.EarlyArtistSkips[key(artist)] += weight
			}
		}
		if stats.Disliked {
			result.Disliked = append(result.Disliked, domain.Track{ID: id, Artist: stats.Artist, Artists: stats.Artists, Genre: stats.Genre, Language: stats.Language})
		}
		result.TrackPlays[id] = stats.PlayCount
		result.TrackSkips[id] = stats.SkipCount
		tastePlays := max(0, stats.PlayCount-stats.ExplorationPlays)
		if tastePlays > 0 {
			for _, artist := range domain.ArtistNames(domain.Track{Artist: stats.Artist, Artists: stats.Artists}) {
				result.ArtistPlays[key(artist)] += tastePlays
			}
			if genre := key(stats.Genre); genre != "" {
				result.GenrePlays[genre] += tastePlays
			}
			if language := domain.LanguageKey(stats.Language); language != "" {
				result.LanguagePlays[language] += tastePlays
			}
		}
		if !stats.LastPlayed.IsZero() && now.Sub(stats.LastPlayed) >= 0 && now.Sub(stats.LastPlayed) < 14*24*time.Hour {
			result.RecentTracks[id] = true
		}
	}
	return result
}

func (s *Store) update(track domain.Track, change func(*TrackStats)) error {
	if strings.TrimSpace(track.ID) == "" {
		return errors.New("track ID is empty")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.mu.RLock()
	current := s.tracks
	s.mu.RUnlock()
	next := make(map[string]TrackStats, len(current)+1)
	for id, stats := range current {
		next[id] = stats
	}
	stats := next[track.ID]
	if track.Artist != "" {
		stats.Artist = track.Artist
		stats.Artists = domain.ArtistNames(track)
	} else if len(track.Artists) > 0 {
		stats.Artists = domain.ArtistNames(track)
	}
	if track.Genre != "" {
		stats.Genre = track.Genre
	}
	if track.Language != "" {
		stats.Language = track.Language
	}
	change(&stats)
	next[track.ID] = stats
	if err := s.write(next); err != nil {
		return err
	}
	s.mu.Lock()
	s.tracks = next
	s.revision++
	s.mu.Unlock()
	return nil
}

func (s *Store) write(tracks map[string]TrackStats) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(tracks, "", "  ")
	if err != nil {
		return err
	}
	temp := s.path + ".tmp"
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(temp, s.path); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return nil
}

func key(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
