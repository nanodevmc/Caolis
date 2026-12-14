package library

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestMediaHandlerServesAudioRanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.mp3")
	if err := os.WriteFile(path, []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog := NewCatalog()
	catalog.Merge([]domain.Track{{ID: "track-id", Path: path}})
	handler := NewMediaHandler(http.NotFoundHandler(), catalog)
	request := httptest.NewRequest(http.MethodGet, "/media/track-id", nil)
	request.Header.Set("Range", "bytes=2-5")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusPartialContent || response.Body.String() != "2345" {
		t.Fatalf("got status %d body %q", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "audio/mpeg" {
		t.Fatalf("got content type %q", got)
	}
}

func TestMediaHandlerRejectsUnknownTrack(t *testing.T) {
	handler := NewMediaHandler(http.NotFoundHandler(), NewCatalog())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/media/missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("got status %d", response.Code)
	}
}

func TestMediaHandlerServesEmbeddedArtwork(t *testing.T) {
	catalog := NewCatalog()
	catalog.Merge([]domain.Track{{ID: "cover-id", Artwork: []byte("cover-bytes"), ArtworkType: "image/jpeg"}})
	handler := NewMediaHandler(http.NotFoundHandler(), catalog)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/art/cover-id", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "image/jpeg" || response.Body.String() != "cover-bytes" {
		t.Fatalf("unexpected artwork response: code=%d type=%q body=%q", response.Code, response.Header().Get("Content-Type"), response.Body.String())
	}
}
