package lyrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
	got, err := NewProvider().Lookup(context.Background(), Query{Title: "track"})
	if err != nil || got != nil {
		t.Fatalf("empty artist should skip lookup, got=%+v err=%v", got, err)
	}
}
