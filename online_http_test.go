package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestProviderURLValidation(t *testing.T) {
	for _, address := range []string{"http://archive.org/file", "https://archive.org.evil.test/file", "https://user@archive.org/file", "https://127.0.0.1/file"} {
		if safeProviderURL(address) {
			t.Errorf("accepted %s", address)
		}
	}
	if !safeProviderURL("https://ia800000.archive.org/file") {
		t.Fatal("rejected archive host")
	}
	if !safeProviderURL("https://zaycev.ember.zerocdn.com/track/1.mp3") || safeProviderURL("https://other.zerocdn.com/file") {
		t.Fatal("unexpected Zaycev CDN validation")
	}
}

func TestCachedOnlineAudioSupportsRange(t *testing.T) {
	root := t.TempDir()
	address := "https://archive.org/download/example/audio.mp3"
	sum := sha256.Sum256([]byte(address))
	dir := filepath.Join(root, "open-audio")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%x.audio", sum)), []byte("0123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	service := &AppService{artCache: filepath.Join(root, "artwork"), onlineTracks: map[string]domain.Track{
		"id": {ID: "id", Source: "Internet Archive", StreamURL: address},
	}}
	req := httptest.NewRequest(http.MethodGet, "/online-media/id", nil)
	req.Header.Set("Range", "bytes=2-5")
	response := httptest.NewRecorder()
	service.onlineHTTP(http.NotFoundHandler()).ServeHTTP(response, req)
	if response.Code != http.StatusPartialContent || response.Body.String() != "2345" {
		t.Fatalf("status=%d body=%q", response.Code, response.Body.String())
	}
}
