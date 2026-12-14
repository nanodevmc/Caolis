package library

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestCatalogMergesAndUpdatesTracksSafely(t *testing.T) {
	catalog := NewCatalog()
	catalog.Merge([]domain.Track{{ID: "one", Title: "Song", Path: `C:\Music\song.mp3`}})
	if _, ok := catalog.Update("one", func(track *domain.Track) { track.Liked = true }); !ok {
		t.Fatal("expected existing track to update")
	}
	track, ok := catalog.Get("one")
	if !ok || !track.Liked {
		t.Fatalf("expected liked track, got %#v", track)
	}
	if _, ok := catalog.Update("missing", func(track *domain.Track) { track.Liked = true }); ok {
		t.Fatal("missing track must not be updated")
	}
}

func TestCatalogRemoveRootUsesPathBoundary(t *testing.T) {
	catalog := NewCatalog()
	catalog.Merge([]domain.Track{
		{ID: "inside", Path: `C:\Music\album\song.mp3`},
		{ID: "neighbor", Path: `C:\MusicBackup\song.mp3`},
	})
	got := catalog.RemoveRoot(`C:\Music`)
	if len(got) != 1 || got[0].ID != "neighbor" {
		t.Fatalf("unexpected remaining tracks: %#v", got)
	}
}
