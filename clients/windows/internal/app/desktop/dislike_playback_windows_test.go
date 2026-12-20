//go:build windows

package desktop

import (
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/listening"
)

func TestDislikeAdvancesAndRemovesCurrentTrack(t *testing.T) {
	m := PlaybackModel(t)
	var err error
	m.Stats, err = listening.Open(filepath.Join(t.TempDir(), "listening.json"))
	if err != nil {
		t.Fatal(err)
	}
	m.Page = "full"
	m.Post = func(func()) {}
	current := m.ActiveTrack
	next := domain.Track{ID: "next"}
	if err := m.Queue.Replace([]domain.Track{current, next}, current.ID); err != nil {
		t.Fatal(err)
	}
	if !m.Queue.Status().IsPlaying {
		m.Queue.TogglePlayback()
	}
	m.Dislike(current)
	if m.LoadCancel != nil {
		defer m.LoadCancel()
	}
	state := m.Queue.Snapshot()
	if !m.Stats.IsDisliked(current.ID) || m.ActiveTrack.ID != next.ID || state.CurrentID != next.ID ||
		!state.IsPlaying || len(state.Queue) != 1 || state.Queue[0].ID != next.ID {
		t.Fatalf("dislike did not advance: %+v, active %s", state, m.ActiveTrack.ID)
	}
}

func TestDislikeLastTrackStopsPlayback(t *testing.T) {
	m := PlaybackModel(t)
	var err error
	m.Stats, err = listening.Open(filepath.Join(t.TempDir(), "listening.json"))
	if err != nil {
		t.Fatal(err)
	}
	m.Page = "full"
	m.Dislike(m.ActiveTrack)
	if state := m.Queue.Snapshot(); state.IsPlaying || len(state.Queue) != 0 || m.HasActive {
		t.Fatalf("last disliked track is still active: %+v", state)
	}
}
