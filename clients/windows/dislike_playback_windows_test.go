//go:build windows

package main

import (
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/listening"
)

func TestDislikeAdvancesAndRemovesCurrentTrack(t *testing.T) {
	m := playbackModel(t)
	var err error
	m.stats, err = listening.Open(filepath.Join(t.TempDir(), "listening.json"))
	if err != nil {
		t.Fatal(err)
	}
	m.page = "full"
	m.post = func(func()) {}
	current := m.activeTrack
	next := domain.Track{ID: "next"}
	if err := m.queue.Replace([]domain.Track{current, next}, current.ID); err != nil {
		t.Fatal(err)
	}
	if !m.queue.Status().IsPlaying {
		m.queue.TogglePlayback()
	}
	m.dislike(current)
	if m.loadCancel != nil {
		defer m.loadCancel()
	}
	state := m.queue.Snapshot()
	if !m.stats.IsDisliked(current.ID) || m.activeTrack.ID != next.ID || state.CurrentID != next.ID ||
		!state.IsPlaying || len(state.Queue) != 1 || state.Queue[0].ID != next.ID {
		t.Fatalf("dislike did not advance: %+v, active %s", state, m.activeTrack.ID)
	}
}

func TestDislikeLastTrackStopsPlayback(t *testing.T) {
	m := playbackModel(t)
	var err error
	m.stats, err = listening.Open(filepath.Join(t.TempDir(), "listening.json"))
	if err != nil {
		t.Fatal(err)
	}
	m.page = "full"
	m.dislike(m.activeTrack)
	if state := m.queue.Snapshot(); state.IsPlaying || len(state.Queue) != 0 || m.hasActive {
		t.Fatalf("last disliked track is still active: %+v", state)
	}
}
