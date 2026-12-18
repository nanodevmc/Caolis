package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

type artistPageResult struct {
	Tracks []domain.Track `json:"tracks"`
	Done   bool           `json:"done"`
	Error  string         `json:"error"`
}

func readArtistPage(t *testing.T, text string) artistPageResult {
	t.Helper()
	var page artistPageResult
	if err := json.Unmarshal([]byte(text), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func TestArtistSearchPublishesBeforeCompletionAndKeepsPartialResults(t *testing.T) {
	registry := artistSearchRegistry{active: make(map[int64]*artistSearch)}
	finish := make(chan struct{})
	id := registry.start(func(ctx context.Context, publish func([]domain.Track)) error {
		publish([]domain.Track{{ID: "first"}})
		select {
		case <-finish:
		case <-ctx.Done():
		}
		return errors.New("page unavailable")
	})
	defer registry.cancel(id)
	first := readArtistPage(t, registry.nextPage(id))
	if first.Done || len(first.Tracks) != 1 || first.Tracks[0].ID != "first" {
		t.Fatalf("first page: %+v", first)
	}
	close(finish)
	last := readArtistPage(t, registry.nextPage(id))
	if !last.Done || last.Error != "page unavailable" {
		t.Fatalf("terminal page: %+v", last)
	}
	if page := readArtistPage(t, registry.nextPage(id)); !page.Done || page.Error == "" {
		t.Fatalf("released handle: %+v", page)
	}
}

func TestArtistSearchCancellationUnblocksWaiter(t *testing.T) {
	registry := artistSearchRegistry{active: make(map[int64]*artistSearch)}
	stopped := make(chan struct{})
	id := registry.start(func(ctx context.Context, _ func([]domain.Track)) error {
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	})
	result := make(chan string, 1)
	go func() { result <- registry.nextPage(id) }()
	registry.cancel(id)
	select {
	case text := <-result:
		if page := readArtistPage(t, text); !page.Done || page.Error == "" {
			t.Fatalf("cancelled page: %+v", page)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancelled waiter did not return")
	}
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("provider did not stop")
	}
}

func TestArtistSearchConcurrentPages(t *testing.T) {
	registry := artistSearchRegistry{active: make(map[int64]*artistSearch)}
	id := registry.start(func(_ context.Context, publish func([]domain.Track)) error {
		var workers sync.WaitGroup
		for i := 0; i < 100; i++ {
			workers.Add(1)
			go func(i int) {
				defer workers.Done()
				publish([]domain.Track{{ID: fmt.Sprint(i)}})
			}(i)
		}
		workers.Wait()
		return nil
	})
	defer registry.cancel(id)
	seen := make(map[string]bool)
	for {
		page := readArtistPage(t, registry.nextPage(id))
		if page.Done {
			if page.Error != "" {
				t.Fatal(page.Error)
			}
			break
		}
		for _, track := range page.Tracks {
			if seen[track.ID] {
				t.Fatalf("duplicate track %q", track.ID)
			}
			seen[track.ID] = true
		}
	}
	if len(seen) != 100 {
		t.Fatalf("received %d tracks", len(seen))
	}
}

func TestLiveArtistSearchStreamsCompleteMetadata(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("live provider test")
	}
	id := StartCatalogArtistSearch("CUPSIZE")
	defer CancelCatalogArtistSearch(id)
	seen := make(map[string]bool)
	for {
		page := readArtistPage(t, AwaitCatalogArtistPageJSON(id))
		for _, track := range page.Tracks {
			seen[track.ID] = true
		}
		if page.Done {
			if page.Error != "" {
				t.Fatal(page.Error)
			}
			break
		}
	}
	if len(seen) <= 10 {
		t.Fatalf("only %d tracks returned", len(seen))
	}
	t.Logf("CUPSIZE: %d unique tracks", len(seen))
}
