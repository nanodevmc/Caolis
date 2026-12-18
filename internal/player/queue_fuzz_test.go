package player

import (
	"math"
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
		}
	})
}
