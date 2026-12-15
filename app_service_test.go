package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestCacheArtworkSkipsDiskWorkForTracksWithoutArtwork(t *testing.T) {
	cacheDir := filepath.Join(t.TempDir(), "artwork")
	service := &AppService{artCache: cacheDir}
	track := domain.Track{ID: "track-id"}

	service.cacheArtwork(&track)

	if _, err := os.Stat(cacheDir); !os.IsNotExist(err) {
		t.Fatalf("cache directory should not be created for a track without artwork, stat error = %v", err)
	}
	if track.ArtworkURL != "" {
		t.Fatalf("track without artwork got URL %q", track.ArtworkURL)
	}
}

func TestCacheArtworkStoresEmbeddedImage(t *testing.T) {
	cacheDir := filepath.Join(t.TempDir(), "artwork")
	service := &AppService{artCache: cacheDir}
	track := domain.Track{ID: "track-id", Artwork: []byte("image-bytes"), ArtworkType: "image/jpeg"}

	service.cacheArtwork(&track)

	imagePath := filepath.Join(cacheDir, "track-id.jpg")
	data, err := os.ReadFile(imagePath)
	if err != nil {
		t.Fatalf("cached image was not written: %v", err)
	}
	if string(data) != "image-bytes" {
		t.Fatalf("cached image = %q, want %q", data, "image-bytes")
	}
	if track.ArtworkURL != "/art/track-id" || track.ArtworkPath != imagePath || track.Artwork != nil {
		t.Fatalf("track artwork fields were not updated: %#v", track)
	}
}
