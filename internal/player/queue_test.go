package player

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestReplaceStartsAtRequestedTrackAndNextAdvances(t *testing.T) {
	q := NewQueue()
	tracks := []domain.Track{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
	if err := q.Replace(tracks, "a"); err != nil {
		t.Fatal(err)
	}
	if got := q.Snapshot(); got.CurrentID != "a" || !got.IsPlaying {
		t.Fatalf("unexpected starting state: %#v", got)
	}
	track, err := q.Next()
	if err != nil || track.ID != "b" {
		t.Fatalf("next track = %#v, err=%v; want b", track, err)
	}
}

func TestNextStopsAtEndUnlessRepeatEnabled(t *testing.T) {
	q := NewQueue()
	tracks := []domain.Track{{ID: "a"}, {ID: "b"}}
	if err := q.Replace(tracks, "b"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Next(); err != nil {
		t.Fatal(err)
	}
	if got := q.Snapshot(); got.IsPlaying || got.CurrentID != "b" {
		t.Fatalf("queue should stop on last track: %#v", got)
	}
	q.SetOptions(true, false)
	track, err := q.Next()
	if err != nil || track.ID != "a" || !q.Snapshot().IsPlaying {
		t.Fatalf("repeat did not wrap to first track: %#v, %v", track, err)
	}
}

func TestEmptyQueueDoesNotStart(t *testing.T) {
	q := NewQueue()
	if q.TogglePlayback() {
		t.Fatal("empty queue must stay paused")
	}
	if _, err := q.Next(); err != ErrEmptyQueue {
		t.Fatalf("got error %v, want ErrEmptyQueue", err)
	}
}
