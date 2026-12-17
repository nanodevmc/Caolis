//go:build windows

package main

import (
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
)

func playbackModel(t *testing.T) *model {
	t.Helper()
	root := t.TempDir()
	settings, err := preferences.Open(filepath.Join(root, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.Update(func(s *preferences.Settings) { s.Autoplay = false }); err != nil {
		t.Fatal(err)
	}
	track := domain.Track{ID: "track", DurationSeconds: 4}
	queue := player.NewQueue()
	if err := queue.Replace([]domain.Track{track}, track.ID); err != nil {
		t.Fatal(err)
	}
	queue.SetPosition(track.ID, 3)
	return &model{settings: settings, queue: queue, sessions: player.NewSessionStore(filepath.Join(root, "session.json")), activeTrack: track, hasActive: true, position: 3, duration: 4, changed: func() {}}
}

func TestPlaybackEndsAtStartWithoutAutoplay(t *testing.T) {
	m := playbackModel(t)
	source, err := openPCM(testWav(t, sampleRate))
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the output callback completing; no audio device is opened.
	m.audio = &audioOutput{source: source, playing: true, ended: true, position: sampleRate * bytesPerFrame}
	m.tick()
	state := m.queue.Snapshot()
	if state.IsPlaying || state.Position != 0 || m.position != 0 || m.audio.source != nil {
		t.Fatalf("end state: %+v, position %v", state, m.position)
	}
	saved, err := m.sessions.Load()
	if err != nil || saved.State.Position != 0 || saved.State.IsPlaying {
		t.Fatalf("saved end state: %+v, %v", saved, err)
	}
}

func TestLastQueueItemAndFailedOutput(t *testing.T) {
	m := playbackModel(t)
	m.step(false)
	if s := m.queue.Snapshot(); s.IsPlaying || s.Position != 0 || m.position != 0 {
		t.Fatalf("queue end: %+v, position %v", s, m.position)
	}
	m.queue.TogglePlayback()
	m.queue.SetPosition("track", 2)
	m.pauseAfterFailure()
	if s := m.queue.Snapshot(); s.IsPlaying || s.Position != 2 {
		t.Fatalf("failed output: %+v", s)
	}
}

func TestVolumeDragDoesNotRebuildModel(t *testing.T) {
	m := playbackModel(t)
	m.changed = func() { t.Fatal("volume drag rebuilt the entire view") }
	for _, value := range []float64{-1, 0.25, 0.75, 2} {
		m.setVolume(value)
		if got := m.queue.Snapshot().Volume; got != max(0, min(1, value)) {
			t.Fatalf("volume %v: got %v", value, got)
		}
	}
}
