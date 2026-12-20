package batch

import (
	"fmt"
	"sync"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestTrackBatchPublishesAllPagesBeforeFinish(t *testing.T) {
	callbacks := make(chan func(), 1000)
	seen := make(map[string]bool)
	b := New(func(f func()) { callbacks <- f }, func(tracks []domain.Track) {
		for _, track := range tracks {
			seen[track.ID] = true
		}
	})
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			b.Add([]domain.Track{{ID: fmt.Sprint(i)}})
		}(i)
	}
	wg.Wait()
	b.Finish(true)
	b.Add([]domain.Track{{ID: "late"}})
	for len(callbacks) > 0 {
		(<-callbacks)()
	}
	if len(seen) != 100 || seen["late"] {
		t.Fatalf("published %d tracks", len(seen))
	}
}

func TestTrackBatchDiscardsCancelledPages(t *testing.T) {
	called := false
	b := New(func(f func()) { f() }, func([]domain.Track) { called = true })
	b.Add([]domain.Track{{ID: "cancelled"}})
	b.Finish(false)
	b.flush()
	if called {
		t.Fatal("cancelled pages were published")
	}
}
