package lyrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShortLyricsDoNotOverrideFullText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/get":
			_, _ = w.Write([]byte(`{"trackName":"Song","artistName":"Artist","plainLyrics":"short"}`))
		case "/api/search":
			_, _ = w.Write([]byte("[]"))
		case "/api/search/get":
			_, _ = w.Write([]byte(`{"result":{"songs":[{"id":12,"name":"Song","artists":[{"name":"Artist"}]}]}}`))
		case "/api/song/lyric":
			_, _ = w.Write([]byte(`{"lrc":{"lyric":"[00:01.00]one\n[00:02.00]two\n[00:03.00]three\n[00:04.00]four"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, neteaseURL: server.URL, client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Song", Artist: "Artist"})
	if err != nil || got == nil || got.Source != "NetEase" || lyricLines(*got) != 4 {
		t.Fatalf("expected full fallback, got %+v, %v", got, err)
	}
}

func TestQQRejectsUnrelatedTracks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"song":{"list":[{"songmid":"x","songname":"Song","singer":[{"name":"Other"}]}]}}}`))
	}))
	defer server.Close()
	p := &Provider{qqURL: server.URL, client: server.Client()}
	got, err := p.lookupQQ(context.Background(), Query{Title: "Song", Artist: "Artist"})
	if err != nil || got != nil {
		t.Fatalf("unrelated lyrics accepted: %+v, %v", got, err)
	}
}
