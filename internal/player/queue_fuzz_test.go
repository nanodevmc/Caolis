package player

import (
	"math"
	"reflect"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func FuzzQueueTransitions(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{0, 0, 1, 2, 2, 3, 4, 5})
	f.Fuzz(func(t *testing.T, ops []byte) {
		// Snapshotting a growing queue is linear in its length. Bound the
		// sequence so the fuzzer can explore more transitions per second.
		if len(ops) > 512 {
			ops = ops[:512]
		}
		q := NewQueue()
		tracks := []domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}}
		for _, op := range ops {
			track := tracks[int(op/10)%len(tracks)]
			switch op % 10 {
			case 0:
				_ = q.Replace([]domain.Track{tracks[0], tracks[0], tracks[1]}, "a")
			case 1:
				q.Add(track)
			case 2:
				_, _ = q.Next()
			case 3:
				_, _ = q.Previous()
			case 4:
				q.Remove(track.ID)
			case 5:
				q.TogglePlayback()
			case 6:
				q.SetOptions(op&16 != 0, op&32 != 0)
			case 7:
				q.SetPosition(track.ID, float64(op))
			case 8:
				state := q.Snapshot()
				if len(state.Queue) > 0 {
					next := NewQueue()
					if err := next.Restore(state); err != nil {
						t.Fatal(err)
					}
					q = next
				}
			case 9:
				_ = q.SetVolume(float64(op) / 255)
			}
			state := q.Snapshot()
			if len(state.Queue) == 0 {
				if state.CurrentID != "" || state.IsPlaying {
					t.Fatalf("empty queue: %+v", state)
				}
			} else if state.CurrentIndex < 0 || state.CurrentIndex >= len(state.Queue) ||
				state.Queue[state.CurrentIndex].ID != state.CurrentID {
				t.Fatalf("invalid current item: %+v", state)
			}
			if math.IsNaN(state.Position) || state.Position < 0 || state.Volume < 0 || state.Volume > 1 {
				t.Fatalf("invalid numeric state: %+v", state)
			}
			if state.Shuffle && len(state.Queue) > 0 {
				if len(state.ShuffleOrder) != len(state.Queue) || state.ShuffleCursor < 0 || state.ShuffleCursor >= len(state.Queue) || state.ShuffleOrder[state.ShuffleCursor] != state.CurrentIndex {
					t.Fatalf("invalid shuffle cursor: %+v", state)
				}
				seen := make([]bool, len(state.Queue))
				for _, index := range state.ShuffleOrder {
					if index < 0 || index >= len(seen) || seen[index] {
						t.Fatalf("invalid shuffle permutation: %+v", state)
					}
					seen[index] = true
				}
			}
		}
	})
}

func FuzzShuffleRecovery(f *testing.F) {
	f.Add([]byte{4, 1, 2, 3, 0, 1})
	f.Add([]byte{1, 0, 255})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			return
		}
		n := 1 + int(data[0]%16)
		tracks := make([]domain.Track, n)
		for i := range tracks {
			tracks[i].ID = string(rune('a' + i))
		}
		q := NewQueue()
		if err := q.Replace(tracks, tracks[0].ID); err != nil {
			t.Fatal(err)
		}
		q.SetOptions(data[1]&1 != 0, true)
		for i := 2; i < len(data) && i < 128; i++ {
			if data[i]&1 != 0 {
				_, _ = q.Next()
			} else {
				_, _ = q.Previous()
			}
		}
		failed := make(map[string]bool)
		for i, track := range tracks {
			failed[track.ID] = data[1+i%(len(data)-1)]&(1<<uint(i%8)) != 0
		}
		before := q.Snapshot()
		next, ok := q.SkipFailed(failed)
		after := q.Snapshot()
		if !ok {
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("failed skip changed state: before=%+v after=%+v", before, after)
			}
			return
		}
		if failed[next.ID] || after.CurrentID != next.ID || after.ShuffleOrder[after.ShuffleCursor] != after.CurrentIndex {
			t.Fatalf("invalid recovery: next=%+v state=%+v", next, after)
		}
	})
}
