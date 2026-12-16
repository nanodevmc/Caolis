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
)

var allowedQuickActions = []string{"like", "queue", "open-app", "settings", "previous", "next", "shuffle"}
var allowedThemes = []string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"}

type Settings struct {
	MusicFolders        []string             `json:"musicFolders"`
	LikedTrackIDs       []string             `json:"likedTrackIds"`
	QuickActions        []string             `json:"quickActions"`
	Theme               string               `json:"theme"`
	Language            string               `json:"language"`
	ProfileName         string               `json:"profileName"`
	HideToTrayOnClose   bool                 `json:"hideToTrayOnClose"`
	KeepRecommendations bool                 `json:"keepRecommendationsInTray"`
	Autoplay            bool                 `json:"autoplay"`
	Volume              float64              `json:"volume"`
	SavedOnlineTracks   []domain.Track       `json:"savedOnlineTracks,omitempty"`
	ImportedProfile     string               `json:"importedProfile,omitempty"`
	TrackFeatures       map[string][]float32 `json:"trackFeatures,omitempty"`
	AudioProfile        []float32            `json:"audioProfile,omitempty"`
	AudioProfileSamples int                  `json:"audioProfileSamples,omitempty"`
}

func Default() Settings {
	return Settings{
		MusicFolders:        []string{},
		LikedTrackIDs:       []string{},
		QuickActions:        []string{"like", "queue", "open-app", "settings"},
		Theme:               "dark-lime",
		Language:            "en",
		ProfileName:         "",
		HideToTrayOnClose:   true,
		KeepRecommendations: true,
		Autoplay:            true,
		Volume:              0.75,
	}
}

type Store struct {
	mu       sync.RWMutex
	path     string
	settings Settings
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
	defer s.mu.RUnlock()
	return clone(s.settings)
}

func (s *Store) Update(change func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := clone(s.settings)
	change(&next)
	if err := normalize(&next); err != nil {
		return err
	}
	if err := s.write(next); err != nil {
		return err
	}
	s.settings = next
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
	s.MusicFolders = slices.Clone(s.MusicFolders)
	s.LikedTrackIDs = slices.Clone(s.LikedTrackIDs)
	s.QuickActions = slices.Clone(s.QuickActions)
	s.SavedOnlineTracks = slices.Clone(s.SavedOnlineTracks)
	s.TrackFeatures = maps.Clone(s.TrackFeatures)
	s.AudioProfile = slices.Clone(s.AudioProfile)
	return s
}
