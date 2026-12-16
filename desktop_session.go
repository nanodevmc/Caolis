package main

import (
	"log"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
)

// enablePlaybackSession loads the previous session before library scans start.
func (s *AppService) enablePlaybackSession(path string) {
	s.sessionStore = player.NewSessionStore(path)
	session, err := s.sessionStore.Load()
	if err != nil {
		log.Printf("load playback session: %v", err)
		return
	}
	s.pendingSession = session
}

func (s *AppService) persistPlaybackSession() {
	if s.sessionStore == nil {
		return
	}
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	state := s.player.Snapshot()
	if len(state.Queue) == 0 && len(s.pendingSession.State.Queue) > 0 {
		return
	}
	s.mu.RLock()
	wave := s.waveActive
	for i := range state.Queue {
		if state.Queue[i].StreamURL != "" {
			// The UI uses a local artwork proxy. Save the original URL.
			state.Queue[i].ArtworkURL = s.onlineArtwork[state.Queue[i].ID]
		}
	}
	s.mu.RUnlock()
	if err := s.sessionStore.Save(player.Session{State: state, Wave: wave}); err != nil {
		log.Printf("save playback session: %v", err)
	}
}

// SavePlaybackPosition ignores late updates from a track that has already changed.
func (s *AppService) SavePlaybackPosition(id string, seconds float64) {
	if s.sessionStore == nil || !s.player.SetPosition(id, seconds) {
		return
	}
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if position, ok := s.player.PositionFor(id); ok {
		if err := s.sessionStore.SavePosition(id, position); err != nil {
			log.Printf("save playback position: %v", err)
		}
	}
}

func (s *AppService) restorePlaybackSession() {
	s.sessionMu.Lock()
	session := s.pendingSession
	s.pendingSession = player.Session{}
	s.sessionMu.Unlock()
	if len(session.State.Queue) == 0 || s.player.Snapshot().CurrentID != "" {
		return
	}
	var online []domain.Track
	for _, track := range session.State.Queue {
		if track.StreamURL != "" {
			online = append(online, track)
		}
	}
	s.registerOnline(online)
	restored := make([]domain.Track, 0, len(session.State.Queue))
	for _, saved := range session.State.Queue {
		if track, ok := s.getTrack(saved.ID); ok && fullTrack(track) {
			restored = append(restored, track)
		}
	}
	if len(restored) == 0 || s.player.Snapshot().CurrentID != "" {
		return
	}
	session.State.Queue = restored
	if err := s.player.Restore(session.State); err != nil {
		return
	}
	s.mu.Lock()
	s.waveActive = session.Wave
	s.mu.Unlock()
	s.publish("player:state", s.player.Snapshot())
	for _, track := range restored {
		if track.ID == s.player.Snapshot().CurrentID {
			s.publish("player:track", track)
			break
		}
	}
}
