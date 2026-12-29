package lyrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestGeniusSearchURLUsesCleanTrackTitle(t *testing.T) {
	address := GeniusSearchURL(Query{Title: "Blue Moon (Official Audio)", Artist: "Singer"})
	u, err := url.Parse(address)
	if err != nil || u.Host != "genius.com" || u.Query().Get("q") != "Singer Blue Moon" {
		t.Fatalf("unexpected Genius search URL %q: %v", address, err)
	}
}

func TestLookupFallsBackToNormalizedSearchMatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		if request.URL.Path == "/api/get" {
			http.NotFound(writer, request)
			return
		}
		_ = json.NewEncoder(writer).Encode([]Record{
			{TrackName: "Династия (Live)", ArtistName: "Villian & Madk1d", SyncedLyrics: "[00:01.00]Строка"},
			{TrackName: "Другой трек", ArtistName: "Другой артист", PlainLyrics: "не тот"},
		})
	}))
	defer server.Close()
	provider := &Provider{baseURL: server.URL, client: server.Client()}
	got, err := provider.Lookup(context.Background(), Query{Title: "Династия", Artist: "Villian"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.SyncedLyrics != "[00:01.00]Строка" {
		t.Fatalf("fallback didn't choose the matching lyrics: %+v", got)
	}
}

func TestLookupSkipsIncompleteQuery(t *testing.T) {
	got, err := NewProvider().Lookup(context.Background(), Query{Artist: "artist"})
	if err != nil || got != nil {
		t.Fatalf("empty title should skip lookup, got=%+v err=%v", got, err)
	}
}

func TestLookupRemovesTitleAnnotations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/get" || r.URL.Query().Get("track_name") != "Blue Moon" {
			t.Errorf("unexpected lyrics query: %s", r.URL)
		}
		_ = json.NewEncoder(w).Encode(Record{TrackName: "Blue Moon", ArtistName: "Singer", PlainLyrics: "Words"})
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Blue Moon (prod. by VHS) [Official Audio]", Artist: "Singer"})
	if err != nil || got == nil || got.PlainLyrics != "Words" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if matchScore(Query{Title: "Blue Moon", Artist: "Singer"}, Record{TrackName: "Blue Moon (Live)", ArtistName: "Singer"}) == 0 {
		t.Fatal("annotated result should match the clean title")
	}
}

func TestLookupFindsRussianTitleWithYoAndSourceAnnotation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get" {
			if r.URL.Query().Get("track_name") != "Ты чё обиделась" {
				t.Errorf("annotation leaked into exact lookup: %s", r.URL)
			}
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("q") == "Ты че обиделась" {
			_ = json.NewEncoder(w).Encode([]Record{
				{TrackName: "Ты че обиделась", ArtistName: "Another Artist", PlainLyrics: "Wrong"},
				{TrackName: "ты че обиделась", ArtistName: "madk1d, и, тёмный принц", SyncedLyrics: "[00:01.00]Example"},
			})
			return
		}
		_ = json.NewEncoder(w).Encode([]Record{})
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Ты чё обиделась (hitmo.net)", Artist: "Madk1d, Тёмный принц"})
	if err != nil || got == nil || got.SyncedLyrics == "" {
		t.Fatalf("result=%+v err=%v", got, err)
	}
}

func TestLookupSearchesByTitleWhenArtistMetadataIsIncomplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/search" || r.URL.Query().Get("q") != "Blue Moon" {
			t.Errorf("unexpected request %s", r.URL)
		}
		_ = json.NewEncoder(w).Encode([]Record{
			{TrackName: "Blue Moon", ArtistName: "Singer", AlbumName: "Album", Duration: 180, SyncedLyrics: "[00:01.00]Hello"},
		})
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Blue Moon", Album: "Album", Duration: 180})
	if err != nil || got == nil || got.SyncedLyrics == "" {
		t.Fatalf("expected a verified title and duration match, got=%+v err=%v", got, err)
	}
}

func TestMatchScoreRejectsWrongArtistAndTitle(t *testing.T) {
	query := Query{Title: "Song", Artist: "Artist A feat. Artist B"}
	if matchScore(query, Record{TrackName: "Song", ArtistName: "Artist B", PlainLyrics: "words"}) == 0 {
		t.Fatal("featured artist should match")
	}
	if matchScore(query, Record{TrackName: "Song", ArtistName: "Someone Else"}) != 0 ||
		matchScore(query, Record{TrackName: "Other Song", ArtistName: "Artist A"}) != 0 {
		t.Fatal("unrelated lyrics must not match")
	}
}

func TestCleanLocalFilenameQuery(t *testing.T) {
	for _, input := range []Query{
		{Title: "Madk1d sexyswag.mp3", Artist: "Madk1d"},
		{Title: "sexyswag - Madk1d", Artist: "Madk1d"},
		{Title: "Madk1d - sexyswag.mp3"},
	} {
		got := cleanQuery(input)
		if got.Title != "sexyswag" || got.Artist != "Madk1d" {
			t.Errorf("%+v -> %+v", input, got)
		}
	}
}

func TestLookupFallsBackWhenLRCLIBIsUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get" || r.URL.Path == "/api/search" {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		if r.URL.Path != "/v1/Singer/Blue Moon" {
			t.Errorf("unexpected fallback path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"lyrics":"Example words"}`))
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, fallbackURL: server.URL + "/v1", client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Blue Moon", Artist: "Singer"})
	if err != nil || got == nil || got.Source != "Lyrics.ovh" || got.PlainLyrics == "" {
		t.Fatalf("fallback failed: got=%+v err=%v", got, err)
	}
}

func TestSearchAfterExactLookupFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get" {
			http.Error(w, "temporary", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode([]Record{{TrackName: "Blue Moon", ArtistName: "Singer", PlainLyrics: "Example"}})
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Blue Moon", Artist: "Singer"})
	if err != nil || got == nil || got.PlainLyrics != "Example" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestLookupReturnsFallbackWhenLRCLIBStalls(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get" {
			close(started)
			<-r.Context().Done()
			return
		}
		if r.URL.Path == "/v1/Singer/Blue Moon" {
			<-started
			_, _ = w.Write([]byte(`{"lyrics":"Fallback words"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	p := &Provider{baseURL: server.URL, fallbackURL: server.URL + "/v1", client: server.Client()}
	got, err := p.Lookup(ctx, Query{Title: "Blue Moon", Artist: "Singer"})
	if err != nil || got == nil || got.Source != "Lyrics.ovh" {
		t.Fatalf("fallback was blocked: %+v, %v", got, err)
	}
}

func TestLookupPrefersSynchronizedLyricsDuringGrace(t *testing.T) {
	fallbackSent := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/get":
			<-fallbackSent
			time.Sleep(40 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(Record{TrackName: "Blue Moon", ArtistName: "Singer", SyncedLyrics: "[00:01.00]Hello"})
		case "/v1/Singer/Blue Moon":
			_, _ = w.Write([]byte(`{"lyrics":"Fallback words"}`))
			close(fallbackSent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	p := &Provider{baseURL: server.URL, fallbackURL: server.URL + "/v1", client: server.Client()}
	got, err := p.Lookup(context.Background(), Query{Title: "Blue Moon", Artist: "Singer"})
	if err != nil || got == nil || got.Source != "LRCLIB" || got.SyncedLyrics == "" {
		t.Fatalf("synchronized lyrics were not preferred: %+v, %v", got, err)
	}
}
