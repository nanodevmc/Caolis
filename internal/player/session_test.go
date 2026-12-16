package player

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSessionRoundTripRestoresPausedQueueAndPosition(t *testing.T) {
	queue := NewQueue()
	if err := queue.Replace([]domain.Track{{ID: "a"}, {ID: "b", DurationSeconds: 120}}, "b"); err != nil {
		t.Fatal(err)
	}
	queue.SetOptions(true, true)
	if !queue.SetPosition("b", 42.5) || queue.SetPosition("a", 9) || queue.SetPosition("b", math.NaN()) {
		t.Fatal("position validation failed")
	}
	store := NewSessionStore(filepath.Join(t.TempDir(), "session.json"))
	if err := store.Save(Session{State: queue.Snapshot(), Wave: true}); err != nil {
		t.Fatal(err)
	}
	session, err := store.Load()
	if err != nil || !session.Wave {
		t.Fatalf("load: %+v, %v", session, err)
	}
	restored := NewQueue()
	if err := restored.Restore(session.State); err != nil {
		t.Fatal(err)
	}
	got := restored.Snapshot()
	if got.CurrentID != "b" || got.Position != 42.5 || got.IsPlaying || !got.Repeat || !got.Shuffle || len(got.Queue) != 2 {
		t.Fatalf("unexpected restored state: %+v", got)
	}
	if err := restored.Restore(session.State); err != ErrQueueActive {
		t.Fatalf("active queue overwritten: %v", err)
	}
}

func TestRestoreDropsInvalidPositionAndMissingCurrent(t *testing.T) {
	queue := NewQueue()
	if err := queue.Restore(State{Queue: []domain.Track{{ID: "a"}}, CurrentID: "missing", Position: 10}); err != nil {
		t.Fatal(err)
	}
	if got := queue.Snapshot(); got.CurrentID != "a" || got.Position != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestRemoveAdvancesOnlyWhenCurrentIsRemoved(t *testing.T) {
	queue := NewQueue()
	if err := queue.Replace([]domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}}, "b"); err != nil {
		t.Fatal(err)
	}
	queue.SetPosition("b", 12)
	if _, changed := queue.Remove("a"); changed {
		t.Fatal("removed a non-current track")
	}
	if got := queue.Snapshot(); got.CurrentID != "b" || got.Position != 12 {
		t.Fatalf("%+v", got)
	}
	if next, changed := queue.Remove("b"); !changed || next.ID != "c" {
		t.Fatalf("next=%+v changed=%t", next, changed)
	}
	if got := queue.Snapshot(); got.CurrentID != "c" || got.Position != 0 {
		t.Fatalf("%+v", got)
	}
	queue.Remove("c")
	if got := queue.Snapshot(); got.CurrentID != "" || got.IsPlaying || len(got.Queue) != 0 {
		t.Fatalf("%+v", got)
	}
}
