package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestZaycevPublicSearchAndLyrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		switch r.URL.Path {
		case "/search.html":
			if r.URL.Query().Get("query_search") != "Song" {
				t.Error("incorrect query")
			}
			data = `{"props":{"initialReduxState":{"playlist":{"info":{"123":{"track":"Song","artistName":"Singer","duration":"03:12","imageJpg":"https://example.org/cover.jpg"}}}}}}`
			fmt.Fprint(w, `<a href="/pages/12/123.shtml">Song</a>`)
		case "/pages/12/123.shtml":
			data = `{"props":{"initialReduxState":{"track":{"info":{"lyrics":["First line","Second line"]}}}}}`
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<script id="__NEXT_DATA__" type="application/json">%s</script>`, data)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client = server.Client()
	c.zaycev = server.URL
	tracks, err := c.SearchSource(context.Background(), "Song", "zaycev")
	if err != nil || len(tracks) != 1 || tracks[0].DurationSeconds != 192 || tracks[0].StreamURL != "zaycev://track/123" {
		t.Fatalf("tracks=%+v err=%v", tracks, err)
	}
	lyrics, err := c.ZaycevLyrics(context.Background(), tracks[0].PageURL)
	if err != nil || lyrics != "First line\nSecond line" {
		t.Fatalf("lyrics=%q err=%v", lyrics, err)
	}
	if _, err := c.ZaycevLyrics(context.Background(), "https://example.org/pages/12/123.shtml"); err == nil {
		t.Fatal("accepted foreign URL")
	}
}

func TestZaycevResolvePlayback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/external/track/filezmeta":
			if r.Method != http.MethodPost {
				t.Error("expected POST")
			}
			fmt.Fprint(w, `{"tracks":[{"id":123,"streaming":"abcdef1234567890"}]}`)
		case "/api/external/track/play/abcdef1234567890":
			fmt.Fprint(w, `{"url":"https://dl.zaycev.net/audio.mp3"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.zaycev = server.Client(), server.URL
	address, err := c.ResolveZaycevStream(context.Background(), "123")
	if err != nil || address != "https://dl.zaycev.net/audio.mp3" {
		t.Fatalf("address=%s err=%v", address, err)
	}
	if _, err := c.ResolveZaycevStream(context.Background(), "../123"); err == nil {
		t.Fatal("accepted invalid ID")
	}
	if _, ok := ZaycevStreamID("zaycev://track/123?x=1"); ok {
		t.Fatal("accepted invalid URI")
	}
}

func TestFullTracksExcludePreviewsAndShortAudio(t *testing.T) {
	tracks := fullTracks([]domain.Track{
		{ID: "preview", StreamURL: "https://example.org/a", DurationSeconds: 180, Preview: true},
		{ID: "short", StreamURL: "https://example.org/b", DurationSeconds: 34},
		{ID: "link", PageURL: "https://example.org"},
		{ID: "full", StreamURL: "https://example.org/c", DurationSeconds: 35},
	})
	if len(tracks) != 1 || tracks[0].ID != "full" {
		t.Fatalf("unexpected tracks: %+v", tracks)
	}
}
