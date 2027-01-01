package online

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestDiscoverArtistsFollowsGuestCredits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/commons" {
			_, _ = w.Write([]byte(`{"query":{"pages":[]}}`))
			return
		}
		artist := r.URL.Query().Get("query")
		id, credit := "123", "Madk1d, Cupsize"
		if artist == "Cupsize" {
			id, credit = "456", "Cupsize"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{
			"id": id, "title": "Song", "duration": 192, "is_streamable": true,
			"license": "CC BY 4.0", "user": map[string]string{"name": credit},
		}}})
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.audius, c.commons, c.archive = server.Client(), server.URL, server.URL+"/commons", nil
	tracks := c.DiscoverArtists(context.Background(), []string{"Madk1d"})
	if len(tracks) != 2 || tracks[0].ID != "audius-123" || tracks[1].ID != "audius-456" {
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
