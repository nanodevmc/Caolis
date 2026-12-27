package core

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCatalogRequestCancellationReleasesWork(t *testing.T) {
	requests := catalogRequests{active: make(map[int64]*catalogRequest)}
	started, stopped := make(chan struct{}), make(chan struct{})
	id := requests.start(func(ctx context.Context) string {
		close(started)
		<-ctx.Done()
		close(stopped)
		return "cancelled"
	})
	<-started
	requests.cancel(id)
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("request context was not cancelled")
	}
	if got := requests.await(id); !strings.Contains(got, "cancelled") {
		t.Fatalf("cancelled handle returned %q", got)
	}
}

func TestCatalogRequestsCompleteIndependentlyAndReleaseHandles(t *testing.T) {
	requests := catalogRequests{active: make(map[int64]*catalogRequest)}
	var workers sync.WaitGroup
	for i := 0; i < 100; i++ {
		i := i
		workers.Add(1)
		go func() {
			defer workers.Done()
			id := requests.start(func(context.Context) string { return fmt.Sprint(i) })
			if got := requests.await(id); got != fmt.Sprint(i) {
				t.Errorf("request %d returned %q", i, got)
			}
		}()
	}
	workers.Wait()
	requests.mu.Lock()
	defer requests.mu.Unlock()
	if len(requests.active) != 0 {
		t.Fatalf("%d request handles remain", len(requests.active))
	}
}
