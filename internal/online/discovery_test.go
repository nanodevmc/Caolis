package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestDiscoverArtistsFollowsGuestCredits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data, link string
		switch r.URL.Query().Get("query_search") {
		case "Madk1d":
			data = `{"props":{"initialReduxState":{"playlist":{"info":{"123":{"track":"Together","artistName":"Madk1d, Cupsize","duration":"03:12"}}}}}}`
			link = "/pages/12/123.shtml"
		case "Cupsize":
			data = `{"props":{"initialReduxState":{"playlist":{"info":{"456":{"track":"Solo","artistName":"Cupsize","duration":"03:10"}}}}}}`
			link = "/pages/12/456.shtml"
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<a href="%s">Track</a><script id="__NEXT_DATA__" type="application/json">%s</script>`, link, data)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	tracks := c.DiscoverArtists(context.Background(), []string{"Madk1d"})
	if len(tracks) != 2 || tracks[0].ID != "zaycev-123" || tracks[1].ID != "zaycev-456" {
		t.Fatalf("guest discovery failed: %+v", tracks)
	}
}

func TestLiveDiscoverArtists(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact Zaycev")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	tracks := NewCatalog().DiscoverArtists(ctx, []string{"Madk1d"})
	if len(tracks) == 0 {
		t.Fatal("no playable artist tracks returned")
	}
	t.Logf("discovered %d playable tracks", len(tracks))
}
