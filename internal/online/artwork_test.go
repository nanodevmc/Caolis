package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestMatchingArtworkRequiresTitleAndArtist(t *testing.T) {
	tracks := []domain.Track{
		{Title: "Song", Artist: "Other", ArtworkURL: "wrong"},
		{Title: "Song", Artist: "Artist", Album: "Single", ArtworkURL: "single"},
		{Title: "Song", Artist: "Artist", Album: "Album", ArtworkURL: "album"},
	}
	if got := matchingArtwork(tracks, "song", "artist", "Album"); got != "album" {
		t.Fatalf("got %q", got)
	}
	if got := matchingArtwork(tracks, "Song", "Unknown", ""); got != "" {
		t.Fatalf("unexpected artwork %q", got)
	}
}

func TestLookupArtworkRemovesTitleAnnotations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("term") != "Singer Blue Moon" {
			t.Errorf("unexpected artwork query: %s", r.URL)
		}
		fmt.Fprint(w, `{"results":[{"trackId":1,"trackName":"Blue Moon (Live)","artistName":"Singer","artworkUrl100":"https://example.com/cover.jpg","trackViewUrl":"https://example.com/song"}]}`)
	}))
	defer server.Close()
	catalog := NewCatalog()
	catalog.client, catalog.itunes = server.Client(), server.URL
	if got := catalog.LookupArtwork(context.Background(), "Blue Moon (prod. by VHS) [Official Audio]", "Singer", ""); got != "https://example.com/cover.jpg" {
		t.Fatalf("got %q", got)
	}
}

func TestLookupArtworkFallsBackToZaycev(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/itunes":
			fmt.Fprint(w, `{"results":[]}`)
		case "/deezer":
			fmt.Fprint(w, `{"data":[]}`)
		case "/search.html":
			fmt.Fprint(w, `<a href="/pages/12/123.shtml">Song</a><script id="__NEXT_DATA__">{"props":{"initialReduxState":{"playlist":{"info":{"123":{"track":"Song","artistName":"Singer","imageJpg":"https://zaycev.net/cover.jpg"}}}}}}</script>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	catalog := NewCatalog()
	catalog.client, catalog.itunes, catalog.deezer, catalog.zaycev = server.Client(), server.URL+"/itunes", server.URL+"/deezer", server.URL
	if got := catalog.LookupArtwork(context.Background(), "Song", "Singer", ""); got != "https://zaycev.net/cover.jpg" {
		t.Fatalf("got %q", got)
	}
}
