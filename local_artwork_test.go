package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
)

func TestFindLocalArtworkUsesCachedImage(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	cache := t.TempDir()
	path := filepath.Join(cache, id+".jpg")
	if err := os.WriteFile(path, []byte("cached image"), 0600); err != nil {
		t.Fatal(err)
	}
	catalog := library.NewCatalog()
	catalog.Merge([]domain.Track{{ID: id, Source: "local"}})
	service := &AppService{catalog: catalog, artCache: cache}
	if got := service.FindLocalArtwork(id); got != "/art/"+id {
		t.Fatalf("unexpected artwork URL %q", got)
	}
	track, _ := catalog.Get(id)
	if track.ArtworkPath != path || track.ArtworkType != "image/jpeg" {
		t.Fatalf("cached artwork was not registered: %+v", track)
	}
	if got := service.FindLocalArtwork("../invalid"); got != "" {
		t.Fatalf("unexpected URL for invalid ID: %q", got)
	}
}
