//go:build windows

package model

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
)

func TestSearchIndexTracksCatalogChanges(t *testing.T) {
	root := t.TempDir()
	local := domain.Track{ID: "local", Title: "Первый трек", Artist: "Artist", Path: filepath.Join(root, "song.mp3")}
	m := &Model{Local: library.NewCatalog(), Query: "первый"}
	m.Local.Upsert([]domain.Track{local})
	if got := m.searchTracks(); len(got) != 1 || got[0].ID != local.ID {
		t.Fatalf("initial search: %+v", got)
	}
	revision := m.searchRevision
	_ = m.searchTracks()
	if m.searchRevision != revision {
		t.Fatal("unchanged catalog rebuilt the index")
	}
	m.Local.Update(local.ID, func(t *domain.Track) { t.Title = "Второй трек" })
	if got := m.searchTracks(); len(got) != 0 {
		t.Fatalf("stale title remained searchable: %+v", got)
	}
	m.Query = "второй трек"
	if got := m.searchTracks(); len(got) != 1 || got[0].Title != "Второй трек" {
		t.Fatalf("updated title: %+v", got)
	}
	m.Local.ForgetRoot(root)
	if got := m.searchTracks(); len(got) != 0 {
		t.Fatalf("removed track remained searchable: %+v", got)
	}
}

func TestLargeSearchIndexUsesLatestQueryAndCatalog(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := NewModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := make([]domain.Track, 1001)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Song %d", i)}
	}
	m.Local.Upsert(tracks)
	m.Page, m.Query = "search", "song 1"
	m.RefreshTracks()
	if !m.SearchIndexPending {
		t.Fatal("large search index did not start asynchronously")
	}
	m.Query = "new title"
	m.Local.Upsert([]domain.Track{{ID: "new", Title: "New title"}})
	m.RefreshTracks()
	apply := func() {
		select {
		case f := <-posts:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("search index worker did not finish")
		}
	}
	apply()
	if !m.SearchIndexPending {
		t.Fatal("stale index was not replaced")
	}
	apply()
	if m.SearchIndexPending || len(m.Tracks) != 1 || m.Tracks[0].ID != "new" {
		t.Fatalf("latest query was not applied: %+v", m.Tracks)
	}
}

func TestIndexedSearchPrefersPlayableDuplicates(t *testing.T) {
	local := domain.Track{ID: "local", Title: "Song", Artist: "Artist", Path: "song.mp3"}
	remote := domain.Track{ID: "remote", Title: "Song", Artist: "Artist", StreamURL: "https://example.test/song"}
	m := &Model{Local: library.NewCatalog(), Query: "artist song", Results: []domain.Track{remote}}
	m.Local.Upsert([]domain.Track{local})
	if got := m.searchTracks(); len(got) != 1 || got[0].ID != local.ID {
		t.Fatalf("duplicate search: %+v", got)
	}
}

func TestLargeSearchRankingDiscardsStaleQueriesAndOnlineResults(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := NewModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := make([]domain.Track, 5001)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Song %d", i)}
	}
	m.Local.Upsert(tracks)
	m.Page, m.Query = "search", "Song 1"
	apply := func() {
		t.Helper()
		select {
		case f := <-posts:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("search worker did not finish")
		}
	}
	m.RefreshTracks()
	apply() // Build the index and start the first ranking.
	if !m.SearchRankPending {
		t.Fatal("large ranking did not start asynchronously")
	}
	m.Query = "Song 5000"
	m.Results = []domain.Track{{ID: "remote", Title: "Song 5000", Artist: "Remote", StreamURL: "stream"}}
	m.searchResultsRevision++
	m.RefreshTracks()
	apply() // The stale ranking is discarded and the latest one is scheduled.
	if !m.SearchRankPending {
		t.Fatal("latest ranking was not scheduled")
	}
	apply()
	if m.SearchRankPending || len(m.Tracks) != 2 || m.Tracks[0].ID != "5000" || m.Tracks[1].ID != "remote" {
		t.Fatalf("latest results: %+v", m.Tracks)
	}
}
