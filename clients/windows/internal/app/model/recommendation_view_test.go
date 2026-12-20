//go:build windows

package model

import (
	"fmt"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
)

func TestProfilePreferencesKeepImportedAndLikedCredits(t *testing.T) {
	m, err := NewModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	m.Local.Upsert([]domain.Track{{ID: "liked", Artist: "First & Nova", Artists: []string{"First", "Nova"}, Genre: "Rap"}})
	raw, err := (profile.Bundle{PreferredArtists: []string{"Imported"}, PreferredGenres: []string{"Jazz"}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	artists, genres := m.profilePreferences(preferences.Settings{LikedTrackIDs: []string{"liked", "missing"}, ImportedProfile: raw})
	if !artists["first"] || !artists["nova"] || !artists["imported"] || !genres["rap"] || !genres["jazz"] {
		t.Fatalf("lost preferences: artists=%v genres=%v", artists, genres)
	}
	if keys := preferenceKeys(artists); len(keys) != 3 || keys[0] != "first" {
		t.Fatalf("unstable preference export: %v", keys)
	}
}

func TestLargeRecommendationsDiscardStaleWork(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := NewModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := make([]domain.Track, 1001)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprint(i), Artist: "Artist"}
	}
	m.Local.Upsert(tracks)
	m.RefreshTracks()
	if !m.RankPending || len(m.Tracks) != 0 {
		t.Fatal("large ranking did not start asynchronously")
	}
	m.Local.Upsert([]domain.Track{{ID: "new", Title: "New"}})
	apply := func() {
		select {
		case f := <-posts:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("ranking worker did not finish")
		}
	}
	apply() // The obsolete result schedules a fresh pass.
	if !m.RankPending {
		t.Fatal("stale ranking was not replaced")
	}
	m.Page = "library"
	m.Tracks = []domain.Track{{ID: "visible"}}
	apply()
	if m.RankPending || len(m.Tracks) != 1 || m.Tracks[0].ID != "visible" {
		t.Fatal("background ranking replaced another page")
	}
	m.GoPage("home")
	if len(m.Tracks) != 1002 {
		t.Fatalf("cached ranking has %d tracks", len(m.Tracks))
	}
}

func TestRecommendationsInvalidateOnPreferencesAndListening(t *testing.T) {
	m, err := NewModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	a, b := domain.Track{ID: "a", Title: "A"}, domain.Track{ID: "b", Title: "B"}
	m.Local.Upsert([]domain.Track{a, b})
	m.RefreshTracks()
	if err := m.Settings.Update(func(s *preferences.Settings) { s.LikedTrackIDs = []string{"b"} }); err != nil {
		t.Fatal(err)
	}
	m.RefreshTracks()
	if m.Tracks[0].ID != "b" || !m.Tracks[0].Liked {
		t.Fatal("like did not invalidate recommendations")
	}
	if err := m.Stats.SetDisliked(b, true); err != nil {
		t.Fatal(err)
	}
	m.RefreshTracks()
	if len(m.Tracks) != 1 || m.Tracks[0].ID != "a" {
		t.Fatal("feedback did not invalidate recommendations")
	}
}
