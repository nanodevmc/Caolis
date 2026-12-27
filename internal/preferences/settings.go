package preferences

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/recommend"
)

var allowedQuickActions = []string{"like", "queue", "open-app", "settings", "previous", "next", "shuffle"}
var allowedThemes = []string{"dark-ink", "dark-lime", "dark-ocean", "dark-violet", "dark-amber"}

type Settings struct {
	WindowsTrayRevision  int                  `json:"windowsTrayRevision,omitempty"`
	WindowsThemeRevision int                  `json:"windowsThemeRevision,omitempty"`
	UISounds             bool                 `json:"uiSounds"`
	ArtistRatings        map[string]int       `json:"artistRatings,omitempty"`
	MusicFolders         []string             `json:"musicFolders"`
	LikedTrackIDs        []string             `json:"likedTrackIds"`
	QuickActions         []string             `json:"quickActions"`
	Theme                string               `json:"theme"`
	Language             string               `json:"language"`
	Animations           string               `json:"animations"`
	ProfileName          string               `json:"profileName"`
	HideToTrayOnClose    bool                 `json:"hideToTrayOnClose"`
	KeepRecommendations  bool                 `json:"keepRecommendationsInTray"`
	Autoplay             bool                 `json:"autoplay"`
	Volume               float64              `json:"volume"`
	SavedOnlineTracks    []domain.Track       `json:"savedOnlineTracks,omitempty"`
	ImportedProfile      string               `json:"importedProfile,omitempty"`
	TrackFeatures        map[string][]float32 `json:"trackFeatures,omitempty"`
	AudioProfile         []float32            `json:"audioProfile,omitempty"`
	AudioProfileSamples  int                  `json:"audioProfileSamples,omitempty"`
}

func Default() Settings {
	return Settings{
		UISounds:            true,
		MusicFolders:        []string{},
		LikedTrackIDs:       []string{},
		QuickActions:        []string{"like", "queue", "open-app", "settings"},
		Theme:               "dark-lime",
		Language:            "en",
		Animations:          "on",
		ProfileName:         "",
		HideToTrayOnClose:   true,
		KeepRecommendations: true,
		Autoplay:            true,
		Volume:              0.75,
	}
}

type Store struct {
	mu       sync.RWMutex
	writeMu  sync.Mutex
	path     string
	settings Settings // immutable after publication
	revision uint64
}

func (s *Store) Revision() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.revision
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, settings: Default()}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err := s.write(s.settings); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err := json.Unmarshal(data, &s.settings); err != nil {
		return nil, err
	}
	if err := normalize(&s.settings); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Snapshot() Settings {
	s.mu.RLock()
	p := s.settings
	s.mu.RUnlock()
	return clone(p)
}

// SnapshotPreferences copies the settings needed by the interface. Library
// metadata and per-track features are available through Snapshot when needed.
func (s *Store) SnapshotPreferences() Settings {
	s.mu.RLock()
	p := s.settings
	s.mu.RUnlock()
	p.SavedOnlineTracks = nil
	p.TrackFeatures = nil
	return clone(p)
}

// SnapshotForRanking includes audio features but omits saved online metadata.
func (s *Store) SnapshotForRanking() Settings {
	s.mu.RLock()
	p := s.settings
	s.mu.RUnlock()
	p.SavedOnlineTracks = nil
	return clone(p)
}

func (s *Store) HasTrackFeatures(id string, count int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return count > 0 && len(s.settings.TrackFeatures[id]) == count
}

func (s *Store) HasSavedOnlineTrack(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, track := range s.settings.SavedOnlineTracks {
		if track.ID == id {
			return true
		}
	}
	return false
}

// TrackFeatures returns only the features needed for a single candidate.
func (s *Store) TrackFeatures(id string) []float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.settings.TrackFeatures[id])
}

func (s *Store) Update(change func(*Settings)) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	next := s.Snapshot()
	change(&next)
	if err := normalize(&next); err != nil {
		return err
	}
	// The callback may retain slices or the settings pointer it received.
	committed := clone(next)
	if err := s.write(committed); err != nil {
		return err
	}
	s.mu.Lock()
	s.settings = committed
	s.revision++
	s.mu.Unlock()
	return nil
}

func (s *Store) write(settings Settings) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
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

func normalize(s *Settings) error {
	if s.Animations == "" {
		s.Animations = "on"
	}
	if !slices.Contains([]string{"on", "off", "system"}, s.Animations) {
		return errors.New("animations must be on, off or system")
	}
	if s.Theme == "" {
		s.Theme = "dark-lime"
	}
	if !slices.Contains(allowedThemes, s.Theme) {
		return errors.New("unsupported theme: " + s.Theme)
	}
	if s.Language == "" {
		s.Language = "en"
	}
	if s.Language != "en" && s.Language != "ru" {
		return errors.New("language must be en or ru")
	}
	if s.Volume < 0 || s.Volume > 1 {
		return errors.New("volume must be between 0 and 1")
	}
	s.MusicFolders = uniqueStrings(s.MusicFolders)
	s.LikedTrackIDs = uniqueStrings(s.LikedTrackIDs)
	s.ArtistRatings = recommend.CleanArtistRatings(s.ArtistRatings)
	if len(s.QuickActions) > 6 {
		return errors.New("at most six quick actions are allowed")
	}
	seen := make(map[string]bool, len(s.QuickActions))
	for _, action := range s.QuickActions {
		if !slices.Contains(allowedQuickActions, action) {
			return errors.New("unsupported quick action: " + action)
		}
		if seen[action] {
			return errors.New("quick actions must be unique")
		}
		seen[action] = true
	}
	return nil
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func clone(s Settings) Settings {
	s.ArtistRatings = maps.Clone(s.ArtistRatings)
	s.MusicFolders = slices.Clone(s.MusicFolders)
	s.LikedTrackIDs = slices.Clone(s.LikedTrackIDs)
	s.QuickActions = slices.Clone(s.QuickActions)
	s.SavedOnlineTracks = slices.Clone(s.SavedOnlineTracks)
	for i := range s.SavedOnlineTracks {
		t := &s.SavedOnlineTracks[i]
		t.Artists = slices.Clone(t.Artists)
		t.Artwork = slices.Clone(t.Artwork)
		t.AudioFeatures = slices.Clone(t.AudioFeatures)
	}
	s.TrackFeatures = maps.Clone(s.TrackFeatures)
	for id, features := range s.TrackFeatures {
		s.TrackFeatures[id] = slices.Clone(features)
	}
	s.AudioProfile = slices.Clone(s.AudioProfile)
	return s
}
