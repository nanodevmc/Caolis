package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestZaycevArtistPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		switch {
		case r.URL.Path == "/search.html":
			data = `{"artist":{"info":{"123":{"name":"Artist","trackCount":3}}}}`
		case r.URL.Path == "/artist/123.shtml":
			id := r.URL.Query().Get("tracks-page")
			if id == "" {
				id = "1"
			}
			data = fmt.Sprintf(`{"playlist":{"info":{"%s":{"track":"Track %s","artistName":"Artist","duration":"2:00","playbackEnabled":true}}}}`, id, id)
			fmt.Fprintf(w, `<a href="/pages/1/%s.shtml"></a><a href="?tracks-page=3"></a>`, id)
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<script id="__NEXT_DATA__">%s</script>`, `{"props":{"initialReduxState":`+data+`}}`)
	}))
	defer server.Close()
	tracks, found, err := searchZaycevArtist(context.Background(), server.URL, "Artist")
	if err != nil || !found || len(tracks) != 3 {
		t.Fatalf("found=%v tracks=%d error=%v", found, len(tracks), err)
	}
}

func TestZaycevSearchReturnsTracksWithoutArtistMatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="/pages/1/10.shtml"></a><a href="/pages/1/11.shtml"></a>`)
		fmt.Fprint(w, `<script id="__NEXT_DATA__">{"props":{"initialReduxState":{"playlist":{"info":{"10":{"track":"Song","artistName":"Artist","duration":"2:00"},"11":{"track":"Preview","artistName":"Artist","duration":"0:29"}}}}}}</script>`)
	}))
	defer server.Close()
	tracks, found, err := searchZaycevArtistPages(context.Background(), server.URL, "Song", func([]domain.Track) {
		t.Error("non-artist search should return its tracks directly")
	})
	if err != nil || found || len(tracks) != 1 || tracks[0].ID != "zaycev-10" {
		t.Fatalf("found=%v tracks=%+v error=%v", found, tracks, err)
	}
}

func TestZaycevArtistPublishesBeforeAllPagesFinish(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		if r.URL.Path == "/search.html" {
			data = `{"artist":{"info":{"123":{"name":"Artist","trackCount":2}}}}`
		} else if r.URL.Path == "/artist/123.shtml" {
			id := "1"
			if r.URL.Query().Get("tracks-page") == "2" {
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
				id = "2"
			}
			data = fmt.Sprintf(`{"playlist":{"info":{"%s":{"track":"Track %s","artistName":"Artist","duration":"2:00"}}}}`, id, id)
			fmt.Fprintf(w, `<a href="/pages/1/%s.shtml"></a>`, id)
		} else {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<script id="__NEXT_DATA__">%s</script>`, `{"props":{"initialReduxState":`+data+`}}`)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pages := make(chan int, 2)
	done := make(chan int, 1)
	go func() {
		tracks, _, _ := searchZaycevArtistPages(ctx, server.URL, "Artist", func(page []domain.Track) { pages <- len(page) })
		done <- len(tracks)
	}()
	select {
	case n := <-pages:
		if n != 1 {
			t.Fatalf("first page has %d tracks", n)
		}
	case <-ctx.Done():
		close(release)
		t.Fatal("first page was not published")
	}
	close(release)
	select {
	case n := <-done:
		if n != 2 {
			t.Fatalf("total tracks: %d", n)
		}
	case <-ctx.Done():
		t.Fatal("pagination did not finish")
	}
}

func TestLiveArtistPagination(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("live provider test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tracks, found, err := searchZaycevArtist(ctx, "https://zaycev.net", "CUPSIZE")
	if err != nil || !found || len(tracks) <= 10 {
		t.Fatalf("found=%v tracks=%d error=%v", found, len(tracks), err)
	}
	for _, track := range tracks {
		if !strings.HasPrefix(track.ID, "zaycev-") || !artistMatches(track, "CUPSIZE") {
			t.Fatalf("unexpected track %q", track.ID)
		}
	}
	t.Logf("CUPSIZE: %d playable tracks across artist pages", len(tracks))
}
