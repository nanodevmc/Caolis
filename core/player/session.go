package player

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
)

// Session contains the queue and playback position. Local paths are resolved
// against the library after scanning instead of being trusted from disk.
type Session struct {
	State       State    `json:"state"`
	Wave        bool     `json:"wave"`
	WaveArtists []string `json:"waveArtists,omitempty"`
}

type SessionStore struct{ path string }

func NewSessionStore(path string) *SessionStore { return &SessionStore{path: path} }

func (s *SessionStore) Load() (Session, error) {
	var session Session
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return session, nil
	}
	if err != nil {
		return session, err
	}
	err = json.Unmarshal(data, &session)
	if err != nil {
		return session, err
	}
	if data, readErr := os.ReadFile(s.path + ".position"); readErr == nil {
		var position savedPosition
		if json.Unmarshal(data, &position) == nil && position.ID == session.State.CurrentID &&
			!math.IsNaN(position.Seconds) && !math.IsInf(position.Seconds, 0) && position.Seconds >= 0 {
			session.State.Position = position.Seconds
		}
	}
	return session, err
}

func (s *SessionStore) Save(session Session) error {
	if err := writeSessionFile(s.path, session); err != nil {
		return err
	}
	if err := os.Remove(s.path + ".position"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

type savedPosition struct {
	ID      string  `json:"id"`
	Seconds float64 `json:"seconds"`
}

// SavePosition avoids rewriting the full queue during playback.
func (s *SessionStore) SavePosition(id string, seconds float64) error {
	return writeSessionFile(s.path+".position", savedPosition{ID: id, Seconds: seconds})
}

func writeSessionFile(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return nil
}
