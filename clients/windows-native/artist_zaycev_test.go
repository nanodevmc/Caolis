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
