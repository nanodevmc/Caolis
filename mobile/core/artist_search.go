package core

import (
	"context"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/online"
)

type artistSearch struct {
	cancel context.CancelFunc
	stop   chan struct{}
	pages  chan []domain.Track
	timer  *time.Timer
	err    error // published by closing pages
}

type artistSearchRegistry struct {
	mu     sync.Mutex
	next   int64
	active map[int64]*artistSearch
}

var artistSearches = artistSearchRegistry{active: make(map[int64]*artistSearch)}

func (s *artistSearchRegistry) start(run func(context.Context, func([]domain.Track)) error) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	// Zaycev returns at most 100 artist pages. A slow or abandoned reader must
	// never block the provider's concurrent page requests.
	req := &artistSearch{cancel: cancel, stop: make(chan struct{}), pages: make(chan []domain.Track, 101)}
	s.mu.Lock()
	s.next++
	id := s.next
	s.active[id] = req
	req.timer = time.AfterFunc(2*time.Minute, func() { s.cancel(id) })
	s.mu.Unlock()
	go func() {
		defer cancel()
		defer close(req.pages)
		req.err = run(ctx, func(tracks []domain.Track) {
			if len(tracks) == 0 {
				return
			}
			select {
			case req.pages <- tracks:
			case <-ctx.Done():
			}
		})
	}()
	return id
}

func (s *artistSearchRegistry) cancel(id int64) {
	s.mu.Lock()
	req := s.active[id]
	delete(s.active, id)
	s.mu.Unlock()
	if req != nil {
		req.timer.Stop()
		close(req.stop)
		req.cancel()
	}
}

func (s *artistSearchRegistry) nextPage(id int64) string {
	s.mu.Lock()
	req := s.active[id]
	s.mu.Unlock()
	if req == nil {
		return jsonString(map[string]any{"done": true, "error": "artist search was cancelled or expired"})
	}
	select {
	case <-req.stop:
		return jsonString(map[string]any{"done": true, "error": "artist search was cancelled"})
	case page, ok := <-req.pages:
		if ok {
			return jsonString(map[string]any{"tracks": page, "done": false})
		}
		s.cancel(id)
		if req.err != nil {
			return jsonString(map[string]any{"done": true, "error": req.err.Error()})
		}
		return jsonString(map[string]any{"done": true})
	}
}

// StartCatalogArtistSearch streams matching artist pages to Android.
func StartCatalogArtistSearch(name string) int64 {
	return artistSearches.start(func(ctx context.Context, publish func([]domain.Track)) error {
		tracks, found, err := online.NewCatalog().SearchZaycevArtistPages(ctx, name, publish)
		if !found {
			publish(tracks)
		}
		return err
	})
}

// AwaitCatalogArtistPageJSON waits for a page or the terminal result.
func AwaitCatalogArtistPageJSON(id int64) string { return artistSearches.nextPage(id) }

// CancelCatalogArtistSearch releases the handle and stops outstanding requests.
func CancelCatalogArtistSearch(id int64) { artistSearches.cancel(id) }
