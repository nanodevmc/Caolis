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

func TestShuffleVisitsEachOccurrenceAndRestoresHistory(t *testing.T) {
	q := NewQueue()
	tracks := []domain.Track{{ID: "a"}, {ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	if err := q.Replace(tracks, "b"); err != nil {
		t.Fatal(err)
	}
	q.SetOptions(false, true)
	visited := map[int]bool{q.Status().CurrentIndex: true}
	_, _ = q.Next()
	first := q.Status().CurrentIndex
	visited[first] = true
	_, _ = q.Next()
	second := q.Status().CurrentIndex
	visited[second] = true
	if _, err := q.Previous(); err != nil || q.Status().CurrentIndex != first {
		t.Fatalf("previous did not follow shuffle history: %+v, %v", q.Snapshot(), err)
	}
	restored := NewQueue()
	if err := restored.Restore(q.Snapshot()); err != nil {
		t.Fatal(err)
	}
	if _, err := restored.Next(); err != nil || restored.Status().CurrentIndex != second {
		t.Fatalf("restored shuffle order changed: %+v, %v", restored.Snapshot(), err)
	}
	for len(visited) < len(tracks) {
		if _, err := restored.Next(); err != nil {
			t.Fatal(err)
		}
		index := restored.Status().CurrentIndex
		if visited[index] {
			t.Fatalf("shuffle repeated index %d: %+v", index, restored.Snapshot())
		}
		visited[index] = true
	}
	_, _ = restored.Next()
	if restored.Status().IsPlaying {
		t.Fatal("shuffle continued after the final track")
	}
	restored.SetOptions(true, true)
	last := restored.Status().CurrentIndex
	_, _ = restored.Next()
	if !restored.Status().IsPlaying || restored.Status().CurrentIndex == last {
		t.Fatal("repeat did not start a new shuffled pass")
	}
}

func TestShuffleRepeatPassesIncludeEveryTrack(t *testing.T) {
	tracks := []domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}, {ID: "e"}}
	q := NewQueue()
	if err := q.Replace(tracks, tracks[0].ID); err != nil {
		t.Fatal(err)
	}
	q.SetOptions(true, true)
	current := tracks[0]
	for pass := 0; pass < 100; pass++ {
		seen := map[string]bool{current.ID: true}
		for i := 1; i < len(tracks); i++ {
			var err error
			current, err = q.Next()
			if err != nil || seen[current.ID] {
				t.Fatalf("pass %d repeated %q: %v", pass, current.ID, err)
			}
			seen[current.ID] = true
		}
		previous := current.ID
		var err error
		current, err = q.Next()
		if err != nil || current.ID == previous {
			t.Fatalf("pass boundary repeated %q: %v", previous, err)
		}
	}
}

func TestSkipFailedFollowsShuffleAndPreservesStateWhenExhausted(t *testing.T) {
	tracks := []domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	q := NewQueue()
	if err := q.Replace(tracks, "a"); err != nil {
		t.Fatal(err)
	}
	q.SetOptions(false, true)
	state := q.Snapshot()
	second := tracks[state.ShuffleOrder[1]].ID
	third := tracks[state.ShuffleOrder[2]].ID
	if next, ok := q.SkipFailed(map[string]bool{"a": true, second: true}); !ok || next.ID != third {
		t.Fatalf("expected shuffle item %q, got %+v, %v", third, next, ok)
	}
	before := q.Snapshot()
	if _, ok := q.SkipFailed(map[string]bool{"a": true, "b": true, "c": true, "d": true}); ok {
		t.Fatal("all tracks failed")
	}
	after := q.Snapshot()
	if after.CurrentIndex != before.CurrentIndex || after.ShuffleCursor != before.ShuffleCursor || after.Position != before.Position || after.IsPlaying != before.IsPlaying {
		t.Fatalf("failed skip changed state: before=%+v after=%+v", before, after)
	}
}

func TestShuffleOrderSurvivesEditsAndRejectsInvalidSavedOrder(t *testing.T) {
	q := NewQueue()
	_ = q.Replace([]domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}}, "a")
	q.SetOptions(false, true)
	_, _ = q.Next()
	current := q.Status().CurrentID
	q.Add(domain.Track{ID: "d"}, domain.Track{ID: "e"})
	_, _ = q.Remove("a")
	if current != "a" && q.Status().CurrentID != current {
		t.Fatal("removing another track changed the current item")
	}
	state := q.Snapshot()
	if len(state.ShuffleOrder) != len(state.Queue) || state.ShuffleOrder[state.ShuffleCursor] != state.CurrentIndex {
		t.Fatalf("invalid order after edits: %+v", state)
	}
	state.ShuffleOrder[0] = 999
	restored := NewQueue()
	if err := restored.Restore(state); err != nil {
		t.Fatal(err)
	}
	if got := restored.Snapshot(); got.ShuffleOrder[got.ShuffleCursor] != got.CurrentIndex || got.ShuffleOrder[0] == 999 {
		t.Fatalf("invalid saved shuffle was not repaired: %+v", got)
	}
	restored.SetOptions(false, false)
	if len(restored.Snapshot().ShuffleOrder) != 0 {
		t.Fatal("disabled shuffle retained its order")
	}
}

func TestUpdateWaveUpcomingPreservesPlayback(t *testing.T) {
	q := NewQueue()
	_ = q.Replace([]domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}}, "b")
	q.SetPosition("b", 42)
	q.UpdateWaveUpcoming([]domain.Track{{ID: "d"}, {ID: "a"}, {ID: "e"}})
	s := q.Snapshot()
	if s.CurrentID != "b" || s.CurrentIndex != 1 || s.Position != 42 || !s.IsPlaying || len(s.Queue) != 5 {
		t.Fatalf("playback changed: %+v", s)
	}
	for i, id := range []string{"a", "b", "d", "e", "c"} {
		if s.Queue[i].ID != id {
			t.Fatalf("unexpected queue: %+v", s.Queue)
		}
	}
}
