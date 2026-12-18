package player

import (
	"math"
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

func TestDuplicateTracksAdvanceAndRestoreByPosition(t *testing.T) {
	q := NewQueue()
	tracks := []domain.Track{{ID: "a"}, {ID: "a"}, {ID: "b"}}
	if err := q.Replace(tracks, "a"); err != nil {
		t.Fatal(err)
	}
	if track, err := q.Next(); err != nil || track.ID != "a" || q.Snapshot().CurrentIndex != 1 {
		t.Fatalf("second occurrence: %+v, %v", q.Snapshot(), err)
	}
	saved := q.Snapshot()
	restored := NewQueue()
	if err := restored.Restore(saved); err != nil {
		t.Fatal(err)
	}
	if track, err := restored.Next(); err != nil || track.ID != "b" || restored.Snapshot().CurrentIndex != 2 {
		t.Fatalf("after restore: %+v, %v", restored.Snapshot(), err)
	}
	if _, changed := restored.Remove("a"); changed || restored.Snapshot().CurrentIndex != 0 {
		t.Fatalf("removing prior occurrences: %+v", restored.Snapshot())
	}
}

func TestVolumeRejectsNonFiniteValues(t *testing.T) {
	q := NewQueue()
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if q.SetVolume(v) == nil {
			t.Fatalf("accepted volume %v", v)
		}
	}
	if q.Snapshot().Volume != 0.75 {
		t.Fatal("invalid volume changed state")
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

func TestStatusMatchesSnapshot(t *testing.T) {
	q := NewQueue()
	if err := q.Replace([]domain.Track{{ID: "a"}, {ID: "b"}}, "b"); err != nil {
		t.Fatal(err)
	}
	q.SetOptions(true, true)
	q.SetPosition("b", 12.5)
	s, status := q.Snapshot(), q.Status()
	if status.CurrentID != s.CurrentID || status.CurrentIndex != s.CurrentIndex || status.IsPlaying != s.IsPlaying ||
		status.Repeat != s.Repeat || status.Shuffle != s.Shuffle || status.Volume != s.Volume || status.Position != s.Position {
		t.Fatalf("status %+v differs from snapshot %+v", status, s)
	}
}
