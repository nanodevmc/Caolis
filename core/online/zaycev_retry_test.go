package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestZaycevRetriesTransientSearchAndLyricsPages(t *testing.T) {
	var searches, pages atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		switch r.URL.Path {
		case "/search.html":
			if searches.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			data = "{\"props\":{\"initialReduxState\":{\"playlist\":{\"info\":{\"123\":{\"track\":\"Song\",\"artistName\":\"Singer\",\"duration\":\"03:12\"}}}}}}"
			fmt.Fprint(w, "<a href=\"/pages/12/123.shtml\">Song</a>")
		case "/pages/12/123.shtml":
			if pages.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			data = "{\"props\":{\"initialReduxState\":{\"track\":{\"info\":{\"lyrics\":[\"First line\"]}}}}}"
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "<script id=\"__NEXT_DATA__\" type=\"application/json\">%s</script>", data)
	}))
	defer server.Close()
	catalog := NewCatalog()
	catalog.client, catalog.zaycev = server.Client(), server.URL
	tracks, err := catalog.SearchSource(context.Background(), "Song", "zaycev")
	if err != nil || len(tracks) != 1 {
		t.Fatalf("tracks=%v err=%v", tracks, err)
	}
	lyrics, err := catalog.ZaycevLyrics(context.Background(), tracks[0].PageURL)
	if err != nil || lyrics != "First line" {
		t.Fatalf("lyrics=%q err=%v", lyrics, err)
	}
	if searches.Load() != 2 || pages.Load() != 2 {
		t.Fatalf("searches=%d pages=%d", searches.Load(), pages.Load())
	}
}
