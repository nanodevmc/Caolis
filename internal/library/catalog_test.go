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

func TestCatalogSortedSnapshotInvalidatesOnChanges(t *testing.T) {
	catalog := NewCatalog()
	catalog.Merge([]domain.Track{{ID: "b", Artist: "Artist", Title: "Beta"}, {ID: "a", Artist: "artist", Title: "Alpha"}})
	first := catalog.All()
	if len(first) != 2 || first[0].ID != "a" || first[1].ID != "b" {
		t.Fatalf("unexpected order: %+v", first)
	}
	first[0].Title = "modified snapshot"
	if got := catalog.All()[0].Title; got != "Alpha" {
		t.Fatalf("snapshot changed catalog: %q", got)
	}
	catalog.Update("b", func(track *domain.Track) { track.Title = "Aardvark" })
	if got := catalog.All(); got[0].ID != "b" || got[0].Title != "Aardvark" {
		t.Fatalf("update did not invalidate order: %+v", got)
	}
	catalog.Merge([]domain.Track{{ID: "c", Artist: "A", Title: "New"}})
	if got := catalog.All(); len(got) != 3 || got[0].ID != "c" {
		t.Fatalf("merge did not invalidate order: %+v", got)
	}
}
