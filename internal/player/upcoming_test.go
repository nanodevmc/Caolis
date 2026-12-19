package player

import (
	"reflect"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func upcomingTestQueue(t *testing.T, count int) *Queue {
	t.Helper()
	tracks := make([]domain.Track, count)
	for i := range tracks {
		tracks[i].ID = string(rune('a' + i))
	}
	q := NewQueue()
	if err := q.Replace(tracks, tracks[0].ID); err != nil {
		t.Fatal(err)
	}
	return q
}

func trackIDs(tracks []domain.Track) []string {
	ids := make([]string, len(tracks))
	for i, track := range tracks {
		ids[i] = track.ID
	}
	return ids
}

func TestUpcomingRollsForward(t *testing.T) {
	q := upcomingTestQueue(t, 6)
	if got := trackIDs(q.Upcoming(PrefetchTrackCount)); !reflect.DeepEqual(got, []string{"b", "c", "d"}) {
		t.Fatalf("initial window: %v", got)
	}
	_, _ = q.Next()
	if got := trackIDs(q.Upcoming(PrefetchTrackCount)); !reflect.DeepEqual(got, []string{"c", "d", "e"}) {
		t.Fatalf("advanced window: %v", got)
	}
	if q.Status().CurrentID != "b" {
		t.Fatal("prefetch advanced playback")
	}
}

func TestUpcomingRepeatAndShuffleMatchNext(t *testing.T) {
	q := upcomingTestQueue(t, 5)
	q.SetOptions(true, true)
	// Approach the end of a shuffled pass, then look across its boundary.
	for i := 0; i < 3; i++ {
		_, _ = q.Next()
	}
	want := q.Upcoming(PrefetchTrackCount)
	if len(want) != PrefetchTrackCount {
		t.Fatalf("short shuffled window: %v", trackIDs(want))
	}
	seen := map[string]bool{q.Status().CurrentID: true}
	for _, track := range want {
		var next domain.Track
		var err error
		for i := 0; i < 2*len(q.Snapshot().Queue); i++ {
			next, err = q.Next()
			if err != nil || !seen[next.ID] {
				break
			}
		}
		if err != nil || next.ID != track.ID {
			t.Fatalf("predicted %s, got %s: %v", track.ID, next.ID, err)
		}
		seen[next.ID] = true
	}
}

func TestUpcomingStopsAtEndAndSkipsCurrent(t *testing.T) {
	q := upcomingTestQueue(t, 2)
	_, _ = q.Next()
	if got := q.Upcoming(3); len(got) != 0 {
		t.Fatalf("unexpected tracks at end: %v", trackIDs(got))
	}
	q.SetOptions(true, false)
	if got := trackIDs(q.Upcoming(3)); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("repeat window: %v", got)
	}
}
