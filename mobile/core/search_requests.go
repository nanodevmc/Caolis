package core

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/online"
)

type catalogRequest struct {
	cancel context.CancelFunc
	done   chan struct{}
	timer  *time.Timer
	result string // published by closing done
}

type catalogRequests struct {
	mu     sync.Mutex
	next   int64
	active map[int64]*catalogRequest
}

var searches = catalogRequests{active: make(map[int64]*catalogRequest)}

func (s *catalogRequests) start(run func(context.Context) string) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	req := &catalogRequest{cancel: cancel, done: make(chan struct{})}
	s.mu.Lock()
	s.next++
	id := s.next
	s.active[id] = req
	// An abandoned caller must not retain its result indefinitely.
	req.timer = time.AfterFunc(time.Minute, func() { s.cancel(id) })
	s.mu.Unlock()
	go func() {
		defer close(req.done)
		defer cancel()
		req.result = run(ctx)
	}()
	return id
}

func (s *catalogRequests) await(id int64) string {
	s.mu.Lock()
	req := s.active[id]
	s.mu.Unlock()
	if req == nil {
		return errorJSON(errors.New("catalog search was cancelled or expired"))
	}
	<-req.done
	s.cancel(id)
	return req.result
}

func (s *catalogRequests) cancel(id int64) {
	s.mu.Lock()
	req := s.active[id]
	delete(s.active, id)
	s.mu.Unlock()
	if req != nil {
		req.timer.Stop()
		req.cancel()
	}
}

// StartArtistDiscovery starts a cancellable recommendation search.
func StartArtistDiscovery(seedsJSON string) int64 {
	return searches.start(func(ctx context.Context) string {
		var seeds []string
		if err := json.Unmarshal([]byte(seedsJSON), &seeds); err != nil {
			return errorJSON(err)
		}
		return jsonString(online.NewCatalog().DiscoverArtists(ctx, seeds))
	})
}

// StartCatalogSearch starts a cancellable source request for the Android UI.
func StartCatalogSearch(query, source string) int64 {
	return searches.start(func(ctx context.Context) string { return searchCatalogSource(ctx, query, source) })
}

// AwaitCatalogSearchJSON waits for a started request and releases its handle.
func AwaitCatalogSearchJSON(id int64) string { return searches.await(id) }

// CancelCatalogSearch interrupts network work and releases the request handle.
func CancelCatalogSearch(id int64) { searches.cancel(id) }
