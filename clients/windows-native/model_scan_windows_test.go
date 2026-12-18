//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
)

func TestRescanIgnoresStaleResultsAndRemovesDeletedFiles(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "music")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "Artist - Song.mp3")
	if err := os.WriteFile(path, []byte("no embedded tags"), 0o600); err != nil {
		t.Fatal(err)
	}
	posts := make(chan func(), 8)
	m, err := newModel(filepath.Join(root, "state"), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.settings.Update(func(s *preferences.Settings) { s.MusicFolders = []string{folder} }); err != nil {
		t.Fatal(err)
	}
	awaitPost := func() func() {
		t.Helper()
		select {
		case f := <-posts:
			return f
		case <-time.After(10 * time.Second):
			t.Fatal("scan did not finish")
			return nil
		}
	}
	m.scan()
	stale := awaitPost()
	m.scan()
	stale()
	if !m.scanning || len(m.local.All()) != 0 {
		t.Fatal("an obsolete scan changed the catalog")
	}
	awaitPost()()
	if m.scanning || len(m.local.All()) != 1 {
		t.Fatalf("initial scan: scanning=%v, tracks=%v", m.scanning, m.local.All())
	}
	m.local.Merge([]domain.Track{{ID: "online", StreamURL: "https://example.test/track"}})
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m.scan()
	awaitPost()()
	if tracks := m.local.All(); len(tracks) != 1 || tracks[0].ID != "online" {
		t.Fatalf("rescan retained a deleted file or removed online data: %v", tracks)
	}
}
