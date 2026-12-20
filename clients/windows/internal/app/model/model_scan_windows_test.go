//go:build windows

package model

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
	m, err := NewModel(filepath.Join(root, "state"), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Settings.Update(func(s *preferences.Settings) { s.MusicFolders = []string{folder} }); err != nil {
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
	m.Scan()
	stale := awaitPost()
	m.Scan()
	stale()
	if !m.Scanning || len(m.Local.All()) != 0 {
		t.Fatal("an obsolete scan changed the catalog")
	}
	awaitPost()()
	if m.Scanning || len(m.Local.All()) != 1 {
		t.Fatalf("initial scan: scanning=%v, tracks=%v", m.Scanning, m.Local.All())
	}
	m.Local.Merge([]domain.Track{{ID: "online", StreamURL: "https://example.test/track"}})
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m.Scan()
	awaitPost()()
	if tracks := m.Local.All(); len(tracks) != 1 || tracks[0].ID != "online" {
		t.Fatalf("rescan retained a deleted file or removed online data: %v", tracks)
	}
}
