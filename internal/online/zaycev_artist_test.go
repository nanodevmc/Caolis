package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestZaycevArtistPaginationAndStreaming(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		switch r.URL.Path {
		case "/search.html":
			data = `{"artist":{"info":{"123":{"name":"Artist","trackCount":3}}}}`
		case "/artist/123.shtml":
			id := r.URL.Query().Get("tracks-page")
			if id == "" {
				id = "1"
			}
			if id == "2" {
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
			}
			data = fmt.Sprintf(`{"playlist":{"info":{"%s":{"track":"Track %s","artistName":"Artist","duration":"2:00"}}}}`, id, id)
			fmt.Fprintf(w, `<a href="/pages/1/%s.shtml"></a><a href="?tracks-page=3"></a>`, id)
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":%s}}</script>`, data)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	pages := make(chan []domain.Track, 3)
	type result struct {
		tracks []domain.Track
		found  bool
		err    error
	}
	done := make(chan result, 1)
	go func() {
		tracks, found, err := c.SearchZaycevArtistPages(ctx, "Artist", func(page []domain.Track) { pages <- page })
		done <- result{tracks, found, err}
	}()
	select {
	case page := <-pages:
		if len(page) != 1 {
			t.Fatalf("first page: %+v", page)
		}
	case <-ctx.Done():
		t.Fatal("first page was not published")
	}
	close(release)
	select {
	case got := <-done:
		if got.err != nil || !got.found || len(got.tracks) != 3 {
			t.Fatalf("pagination: %+v", got)
		}
	case <-ctx.Done():
		t.Fatal("pagination did not finish")
	}
	// The regular search API used by Android expands the same artist pages.
	tracks, err := c.SearchSource(ctx, "Artist", "zaycev")
	if err != nil || len(tracks) != 3 {
		t.Fatalf("source search: %d tracks, %v", len(tracks), err)
	}
}

func TestZaycevArtistPagesRetryAndKeepPartialResults(t *testing.T) {
	var retries atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search.html" {
			fmt.Fprint(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":{"artist":{"info":{"123":{"name":"Artist","trackCount":3}}}}}}</script>`)
			return
		}
		page := r.URL.Query().Get("tracks-page")
		if page == "2" && retries.Add(1) == 1 {
			http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		if page == "3" {
			http.NotFound(w, r)
			return
		}
		if page == "" {
			page = "1"
		}
		fmt.Fprintf(w, `<a href="/pages/1/%s.shtml"></a><script id="__NEXT_DATA__">{"props":{"initialReduxState":{"playlist":{"info":{"%s":{"track":"Track %s","artistName":"Artist","duration":"2:00"}}}}}}</script>`, page, page, page)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	tracks, found, err := c.SearchZaycevArtistPages(context.Background(), "Artist", nil)
	if !found || err == nil || len(tracks) != 2 || retries.Load() != 2 {
		t.Fatalf("found=%v tracks=%d attempts=%d err=%v", found, len(tracks), retries.Load(), err)
	}
	if tracks, err := c.SearchSource(context.Background(), "Artist", "zaycev"); len(tracks) != 2 || err == nil {
		t.Fatalf("partial source results: %d, %v", len(tracks), err)
	}
}

func TestZaycevArtistCancellationKeepsPublishedPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search.html" {
			fmt.Fprint(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":{"artist":{"info":{"123":{"name":"Artist","trackCount":2}}}}}}</script>`)
			return
		}
		if r.URL.Query().Get("tracks-page") == "2" {
			<-r.Context().Done()
			return
		}
		fmt.Fprint(w, `<a href="/pages/1/1.shtml"></a><script id="__NEXT_DATA__">{"props":{"initialReduxState":{"playlist":{"info":{"1":{"track":"Track","artistName":"Artist","duration":"2:00"}}}}}}</script>`)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	tracks, found, err := c.SearchZaycevArtistPages(ctx, "Artist", func([]domain.Track) { cancel() })
	if !found || len(tracks) != 1 || err != context.Canceled {
		t.Fatalf("found=%v tracks=%d err=%v", found, len(tracks), err)
	}
}

func TestZaycevNonArtistSearchFiltersPreviews(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="/pages/1/10.shtml"></a><a href="/pages/1/11.shtml"></a>`)
		fmt.Fprint(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":{"playlist":{"info":{"10":{"track":"Song","artistName":"Artist","duration":"2:00"},"11":{"track":"Preview","artistName":"Artist","duration":"0:29"}}}}}}</script>`)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	tracks, found, err := c.SearchZaycevArtistPages(context.Background(), "Song", func([]domain.Track) {
		t.Error("ordinary search should not publish artist pages")
	})
	if err != nil || found || len(tracks) != 1 || tracks[0].ID != "zaycev-10" {
		t.Fatalf("found=%v tracks=%+v err=%v", found, tracks, err)
	}
}

func TestZaycevArtistWithoutCountAndUnrenderedTracks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search.html" {
			fmt.Fprint(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":{"artist":{"info":{"123":{"name":"Artist"}}}}}}</script>`)
			return
		}
		if r.URL.Path != "/artist/123.shtml" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":{"playlist":{"info":{"1":{"track":"Song","artistName":"Artist","duration":"2:00"},"2":{"track":"Other","artistName":"Someone","duration":"2:00"}}}}}}</script>`)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	tracks, found, err := c.SearchZaycevArtistPages(context.Background(), "Artist", nil)
	if err != nil || !found || len(tracks) != 1 || tracks[0].ID != "zaycev-1" || tracks[0].StreamURL == "" {
		t.Fatalf("found=%v tracks=%+v err=%v", found, tracks, err)
	}
}

func TestZaycevExpandsGuestCreditsWithoutDuplicates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		switch r.URL.Path {
		case "/search.html":
			data = `{"artist":{"info":{"123":{"name":"Guest, Host","trackCount":2},"456":{"name":"Other","trackCount":2}}},"playlist":{"info":{"1":{"track":"First","artistName":"Guest, Host","duration":"2:00"}}}}`
		case "/artist/123.shtml":
			data = `{"playlist":{"info":{"1":{"track":"First","artistName":"Guest, Host","duration":"2:00"},"2":{"track":"Second","artistName":"Guest, Host","duration":"2:00"},"3":{"track":"Unrelated","artistName":"Other","duration":"2:00"}}}}`
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":%s}}</script>`, data)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	var published atomic.Int32
	tracks, found, err := c.SearchZaycevArtistPages(context.Background(), "Guest", func(page []domain.Track) { published.Add(int32(len(page))) })
	if err != nil || !found || len(tracks) != 2 || published.Load() != 2 {
		t.Fatalf("found=%v tracks=%+v published=%d err=%v", found, tracks, published.Load(), err)
	}
}

func TestLiveZaycevArtistPagination(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("live provider test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for _, artist := range []string{"CUPSIZE", "madk1d"} {
		t.Run(artist, func(t *testing.T) {
			tracks, found, err := NewCatalog().SearchZaycevArtistPages(ctx, artist, nil)
			// Zaycev lists madk1d under collaboration credits and currently
			// exposes fewer tracks than it does for CUPSIZE.
			minimum := 1
			if artist == "CUPSIZE" {
				minimum = 11
			}
			if err != nil || !found || len(tracks) < minimum {
				t.Fatalf("found=%v tracks=%d err=%v", found, len(tracks), err)
			}
			for _, track := range tracks {
				if !domain.ArtistMatches(track, artist) {
					t.Fatalf("unexpected track %q", track.ID)
				}
			}
			t.Logf("%s: %d tracks", artist, len(tracks))
		})
	}
}
