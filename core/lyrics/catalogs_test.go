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

func TestQQReturnsMatchingTimedLyrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/soso/fcgi-bin/client_search_cp":
			_, _ = w.Write([]byte(`{"data":{"song":{"list":[{"songmid":"wrong","songname":"Song","singer":[{"name":"Other"}]},{"songmid":"right","songname":"Song","singer":[{"name":"Artist"}]}]}}}`))
		case "/lyric/fcgi-bin/fcg_query_lyric_new.fcg":
			if r.URL.Query().Get("songmid") != "right" {
				t.Error("wrong song selected")
			}
			_, _ = w.Write([]byte(`{"lyric":"[00:01.00]one\n[00:02.00]two\n[00:03.00]three\n[00:04.00]four"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	p := &Provider{qqURL: server.URL, client: server.Client()}
	got, err := p.lookupQQ(context.Background(), Query{Title: "Song", Artist: "Artist"})
	if err != nil || got == nil || got.Source != "QQ Music" || lyricLines(*got) != 4 {
		t.Fatalf("unexpected result: %+v, %v", got, err)
	}
}

func TestLyricQuality(t *testing.T) {
	for _, tt := range []struct {
		record         Record
		lines, quality int
	}{
		{Record{}, 0, 0},
		{Record{PlainLyrics: "one\ntwo\nthree"}, 3, 3},
		{Record{PlainLyrics: "one\ntwo\nthree\nfour"}, 4, 50},
		{Record{SyncedLyrics: "[00:01.00]one\n[00:02.00]two\n[00:03.00]three\n[00:04.00]four"}, 4, 100},
		{Record{SyncedLyrics: "[00:01.00]\n[00:02.00]"}, 0, 0},
	} {
		if got := lyricLines(tt.record); got != tt.lines {
			t.Errorf("lines = %d, want %d", got, tt.lines)
		}
		if got := lyricQuality(tt.record); got != tt.quality {
			t.Errorf("quality = %d, want %d", got, tt.quality)
		}
	}
}
