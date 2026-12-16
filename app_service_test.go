package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
)

func TestFullTrackFilter(t *testing.T) {
	tracks := fullTrackList([]domain.Track{
		{ID: "short", DurationSeconds: 34}, {ID: "preview", DurationSeconds: 90, Preview: true},
		{ID: "full", DurationSeconds: 35}, {ID: "unknown"},
	})
	if len(tracks) != 2 || tracks[0].ID != "full" || tracks[1].ID != "unknown" {
		t.Fatalf("unexpected tracks: %+v", tracks)
	}
}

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

func TestPlayWaveKeepsRecommendationOrderAndLoops(t *testing.T) {
	dir := t.TempDir()
	settings, err := preferences.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	history, err := listening.Open(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	catalog := library.NewCatalog()
	catalog.Merge([]domain.Track{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}})
	queue := player.NewQueue()
	service := NewAppService(settings, catalog, queue, history, filepath.Join(dir, "art"))

	track, err := service.PlayWave([]string{"b", "a", "b", "missing"})
	if err != nil {
		t.Fatal(err)
	}
	state := queue.Snapshot()
	if track.ID != "b" || state.CurrentID != "b" || len(state.Queue) != 2 || state.Queue[1].ID != "a" {
		t.Fatalf("wave did not preserve unique recommendation order: track=%#v state=%#v", track, state)
	}
	if !state.Repeat {
		t.Fatal("My Wave queue should repeat continuously")
	}
	if next, err := queue.Next(); err != nil || next.ID != "a" {
		t.Fatalf("next wave item = %#v, err=%v; want a", next, err)
	}
	if next, err := queue.Next(); err != nil || next.ID != "b" {
		t.Fatalf("wave did not cycle back to b: %#v, %v", next, err)
	}
	if _, err := service.PlayFromLibrary("a"); err != nil {
		t.Fatal(err)
	}
	if queue.Snapshot().Repeat {
		t.Fatal("leaving My Wave should stop the wave loop")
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
