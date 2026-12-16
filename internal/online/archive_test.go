package online

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSearchReturnsPlayableCreativeCommonsTracks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/advancedsearch.php" {
			query := r.URL.Query().Get("q")
			for _, required := range []string{"mediatype:audio", "format:MP3", "licenseurl:*creativecommons.org*", `title:"jazz"`, `creator:"jazz"`} {
				if !strings.Contains(query, required) {
					t.Errorf("search query %q does not contain %q", query, required)
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"response":{"docs":[{"identifier":"open-track","title":"Jazz track","creator":["Artist One","Artist Two"],"licenseurl":"https://creativecommons.org/licenses/by/4.0/"},{"identifier":"irrelevant","title":"An unrelated recording","creator":"Someone Else","licenseurl":"https://creativecommons.org/licenses/by/4.0/"},{"identifier":"bad-license","title":"Unlicensed","licenseurl":"https://example.com/terms"}]}}`))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/metadata/") {
			id := strings.TrimPrefix(r.URL.Path, "/metadata/")
			if id == "bad-license" {
				_, _ = w.Write([]byte(`{"metadata":{"licenseurl":"https://example.com/terms"},"files":[{"name":"bad.mp3","format":"128Kbps MP3"}]}`))
				return
			}
			if id == "irrelevant" {
				_, _ = w.Write([]byte(`{"metadata":{"title":"An unrelated recording","creator":"Someone Else","licenseurl":"https://creativecommons.org/licenses/by/4.0/"},"files":[{"name":"unrelated.mp3","format":"128Kbps MP3"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"metadata":{"title":"Jazz track","creator":"Artist One","licenseurl":"https://creativecommons.org/licenses/by/4.0/","language":"eng"},"files":[{"name":"low_64kb.mp3","format":"64Kbps MP3","length":"65.4"},{"name":"high quality.mp3","format":"128Kbps MP3","length":"65.4"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	provider := &Provider{baseURL: server.URL, client: server.Client()}
	tracks, err := provider.Search(context.Background(), "jazz")
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("got %d tracks; want 1", len(tracks))
	}
	track := tracks[0]
	if track.Artist != "Artist One" || track.DurationSeconds != 65 {
		t.Fatalf("unexpected metadata: %#v", track)
	}
	if !strings.HasSuffix(track.StreamURL, "/high%20quality.mp3") {
		t.Fatalf("stream URL does not select and escape the MP3: %q", track.StreamURL)
	}
	if track.LicenseURL == "" || !strings.Contains(track.PageURL, "/details/open-track") || track.ArtworkURL == "" {
		t.Fatalf("source attribution is incomplete: %#v", track)
	}
}

func TestSearchEmptyQueryDoesNotCallArchive(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer server.Close()
	provider := &Provider{baseURL: server.URL, client: server.Client()}
	tracks, err := provider.Search(context.Background(), "   !!!   ")
	if err != nil || len(tracks) != 0 || calls != 0 {
		t.Fatalf("empty query made a request or returned an error: tracks=%d calls=%d err=%v", len(tracks), calls, err)
	}
}

func TestQueryTermsStripOperatorsAndLimitTerms(t *testing.T) {
	terms := queryTerms("jazz) OR * other words here one two three four five")
	if len(terms) > 8 {
		t.Fatalf("query has too many terms: %d", len(terms))
	}
	for _, term := range terms {
		if strings.ContainsAny(term, "*()") {
			t.Fatalf("query operator escaped term sanitizer: %q", term)
		}
	}
}

func TestRelevancePreservesLettersAtTermEdges(t *testing.T) {
	track := domain.Track{Title: "Test", Artist: "Artist"}
	if trackRelevance(track, queryTerms("test")) != 8 || trackRelevance(track, queryTerms("other")) != 0 {
		t.Fatal("exact title should rank above an unrelated query")
	}
}

func TestCreativeCommonsRequiresTrustedDomain(t *testing.T) {
	for _, license := range []string{"https://creativecommons.org/licenses/by/4.0/", "http://creativecommons.org/publicdomain/zero/1.0/"} {
		if !creativeCommons(license) {
			t.Errorf("expected Creative Commons license to pass: %s", license)
		}
	}
	for _, license := range []string{"", "https://example.com/creativecommons.org/licenses/by/4.0/", "javascript:alert(1)"} {
		if creativeCommons(license) {
			t.Errorf("unexpected license accepted: %s", license)
		}
	}
}

func TestChooseAudioFileSkipsPrivateAndPrefersHighQuality(t *testing.T) {
	name, duration := chooseAudioFile([]archiveFile{
		{Name: "private.mp3", Format: "320Kbps MP3", Length: 180.0, Private: true},
		{Name: "low.mp3", Format: "64Kbps MP3", Length: "180.4"},
		{Name: "high.mp3", Format: "128Kbps MP3", Length: "180.9"},
	})
	if name != "high.mp3" || duration != 180 {
		t.Fatalf("got %q (%d seconds); want high.mp3 (180 seconds)", name, duration)
	}
}

func TestSearchRejectsInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer server.Close()
	provider := &Provider{baseURL: server.URL, client: server.Client()}
	_, err := provider.Search(context.Background(), "jazz")
	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}
