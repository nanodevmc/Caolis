//go:build windows

package main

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
	m := &model{local: library.NewCatalog(), query: "первый"}
	m.local.Upsert([]domain.Track{local})
	if got := m.searchTracks(); len(got) != 1 || got[0].ID != local.ID {
		t.Fatalf("initial search: %+v", got)
	}
	revision := m.searchRevision
	_ = m.searchTracks()
	if m.searchRevision != revision {
		t.Fatal("unchanged catalog rebuilt the index")
	}
	m.local.Update(local.ID, func(t *domain.Track) { t.Title = "Второй трек" })
	if got := m.searchTracks(); len(got) != 0 {
		t.Fatalf("stale title remained searchable: %+v", got)
	}
	m.query = "второй трек"
	if got := m.searchTracks(); len(got) != 1 || got[0].Title != "Второй трек" {
		t.Fatalf("updated title: %+v", got)
	}
	m.local.ForgetRoot(root)
	if got := m.searchTracks(); len(got) != 0 {
		t.Fatalf("removed track remained searchable: %+v", got)
	}
}

func TestLargeSearchIndexUsesLatestQueryAndCatalog(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := newModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := make([]domain.Track, 1001)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Song %d", i)}
	}
	m.local.Upsert(tracks)
	m.page, m.query = "search", "song 1"
	m.refreshTracks()
	if !m.searchIndexPending {
		t.Fatal("large search index did not start asynchronously")
	}
	m.query = "new title"
	m.local.Upsert([]domain.Track{{ID: "new", Title: "New title"}})
	m.refreshTracks()
	apply := func() {
		select {
		case f := <-posts:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("search index worker did not finish")
		}
	}
	apply()
	if !m.searchIndexPending {
		t.Fatal("stale index was not replaced")
	}
	apply()
	if m.searchIndexPending || len(m.tracks) != 1 || m.tracks[0].ID != "new" {
		t.Fatalf("latest query was not applied: %+v", m.tracks)
	}
}

func TestIndexedSearchPrefersPlayableDuplicates(t *testing.T) {
	local := domain.Track{ID: "local", Title: "Song", Artist: "Artist", Path: "song.mp3"}
	remote := domain.Track{ID: "remote", Title: "Song", Artist: "Artist", StreamURL: "https://example.test/song"}
	m := &model{local: library.NewCatalog(), query: "artist song", results: []domain.Track{remote}}
	m.local.Upsert([]domain.Track{local})
	if got := m.searchTracks(); len(got) != 1 || got[0].ID != local.ID {
		t.Fatalf("duplicate search: %+v", got)
	}
}

func TestLargeSearchRankingDiscardsStaleQueriesAndOnlineResults(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := newModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := make([]domain.Track, 5001)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Song %d", i)}
	}
	m.local.Upsert(tracks)
	m.page, m.query = "search", "Song 1"
	apply := func() {
		t.Helper()
		select {
		case f := <-posts:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("search worker did not finish")
		}
	}
	m.refreshTracks()
	apply() // Build the index and start the first ranking.
	if !m.searchRankPending {
		t.Fatal("large ranking did not start asynchronously")
	}
	m.query = "Song 5000"
	m.results = []domain.Track{{ID: "remote", Title: "Song 5000", Artist: "Remote", StreamURL: "stream"}}
	m.searchResultsRevision++
	m.refreshTracks()
	apply() // The stale ranking is discarded and the latest one is scheduled.
	if !m.searchRankPending {
		t.Fatal("latest ranking was not scheduled")
	}
	apply()
	if m.searchRankPending || len(m.tracks) != 2 || m.tracks[0].ID != "5000" || m.tracks[1].ID != "remote" {
		t.Fatalf("latest results: %+v", m.tracks)
	}
}
