package queue

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
)

func TestSkipFailedPreservesQueueAtEnd(t *testing.T) {
	q := player.NewQueue()
	if err := q.Replace([]domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}}, "b"); err != nil {
		t.Fatal(err)
	}
	failed := map[string]bool{"b": true}
	if next, ok := q.SkipFailed(failed); !ok || next.ID != "c" {
		t.Fatal("expected next track")
	}
	failed["c"] = true
	if _, ok := q.SkipFailed(failed); ok || q.Status().CurrentID != "c" {
		t.Fatal("should stop at queue end")
	}
	q.SetOptions(true, false)
	if next, ok := q.SkipFailed(failed); !ok || next.ID != "a" {
		t.Fatal("expected repeat to wrap")
	}
	failed["a"] = true
	if _, ok := q.SkipFailed(failed); ok || q.Status().CurrentID != "a" {
		t.Fatal("all tracks failed")
	}
}

func TestFailureRecoveryRespectsRepeatedTrackPosition(t *testing.T) {
	q := player.NewQueue()
	if err := q.Replace([]domain.Track{{ID: "a"}, {ID: "b"}, {ID: "a"}, {ID: "c"}}, "b"); err != nil {
		t.Fatal(err)
	}
	_, _ = q.Next()
	next, ok := q.SkipFailed(map[string]bool{"a": true})
	if !ok || next.ID != "c" {
		t.Fatalf("got %+v, %v", next, ok)
	}
}

func TestResolveSessionQueuePreservesOccurrenceAndPosition(t *testing.T) {
	tracks := map[string]domain.Track{"a": {ID: "a"}, "b": {ID: "b"}, "c": {ID: "c"}}
	lookup := func(id string) (domain.Track, bool) { t, ok := tracks[id]; return t, ok }
	state := player.State{CurrentID: "a", CurrentIndex: 3, Position: 42, Queue: []domain.Track{
		{ID: "missing"}, {ID: "a"}, {ID: "b"}, {ID: "a"}, {ID: "c"},
	}}
	got := ResolveSessionQueue(state, lookup)
	if got.CurrentIndex != 2 || got.CurrentID != "a" || got.Position != 42 || len(got.Queue) != 4 {
		t.Fatalf("selected occurrence lost: %+v", got)
	}
	state.CurrentID, state.CurrentIndex = "missing", 0
	got = ResolveSessionQueue(state, lookup)
	if got.CurrentIndex != 0 || got.CurrentID != "a" || got.Position != 0 {
		t.Fatalf("missing selection did not advance: %+v", got)
	}
	state = player.State{CurrentID: "missing", CurrentIndex: 2, Position: 42, Queue: []domain.Track{{ID: "a"}, {ID: "b"}, {ID: "missing"}}}
	got = ResolveSessionQueue(state, lookup)
	if got.CurrentID != "a" || got.Position != 0 {
		t.Fatalf("missing last item did not wrap: %+v", got)
	}
	state = player.State{CurrentID: "missing", Position: 42, Queue: []domain.Track{{ID: "missing"}, {ID: "stream", StreamURL: "https://example.test/a"}}}
	got = ResolveSessionQueue(state, lookup)
	if got.CurrentID != "stream" || len(got.Queue) != 1 || got.Position != 0 {
		t.Fatalf("online fallback lost: %+v", got)
	}
}
