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

func TestCatalogMetadataUpdatePreservesSortedSnapshot(t *testing.T) {
	c := NewCatalog()
	c.Upsert([]domain.Track{{ID: "a", Artist: "Artist", Title: "Alpha"}, {ID: "b", Artist: "Artist", Title: "Beta"}})
	before := c.All()
	c.Upsert([]domain.Track{{ID: "a", Artist: "Artist", Title: "Alpha", Liked: true}})
	if c.sorted == nil || !c.All()[0].Liked || before[0].Liked {
		t.Fatal("metadata update rebuilt or modified the previous snapshot")
	}
	c.Update("b", func(track *domain.Track) { track.Title = "Aardvark" })
	if got := c.All(); got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("title change did not reorder the catalog: %+v", got)
	}
	c.Upsert([]domain.Track{{ID: "c", Artist: "A", Title: "New"}})
	if got := c.All(); len(got) != 3 || got[0].ID != "c" {
		t.Fatalf("new track did not reorder the catalog: %+v", got)
	}
	c.Update("a", func(track *domain.Track) { track.ID = "other" })
	if got, ok := c.Get("a"); !ok || got.ID != "a" {
		t.Fatalf("update changed the catalog key: %+v", got)
	}
}

func TestSetLikedIDsDoesNotSortAndUpdatesCachedSnapshot(t *testing.T) {
	c := NewCatalog()
	c.Upsert([]domain.Track{{ID: "a", Title: "A"}, {ID: "b", Title: "B", Liked: true}})
	c.SetLikedIDs(map[string]bool{"a": true})
	if c.sorted != nil {
		t.Fatal("updating likes sorted the catalog")
	}
	before := c.All()
	revision := c.Revision()
	c.SetLikedIDs(map[string]bool{"a": true})
	if c.Revision() != revision {
		t.Fatal("unchanged likes invalidated the catalog")
	}
	c.SetLikedIDs(map[string]bool{"b": true})
	after := c.All()
	if !before[0].Liked || before[1].Liked || after[0].Liked || !after[1].Liked {
		t.Fatalf("before=%+v after=%+v", before, after)
	}
}
