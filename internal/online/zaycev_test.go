package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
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
	if err != nil || len(tracks) != 1 || tracks[0].DurationSeconds != 192 || tracks[0].StreamURL != "" {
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
