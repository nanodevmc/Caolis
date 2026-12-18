//go:build windows

package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
)

func TestProfilePreferencesKeepImportedAndLikedCredits(t *testing.T) {
	m, err := newModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	m.local.Upsert([]domain.Track{{ID: "liked", Artist: "First & Nova", Artists: []string{"First", "Nova"}, Genre: "Rap"}})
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
	m, err := newModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	tracks := make([]domain.Track, 1001)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprint(i), Artist: "Artist"}
	}
	m.local.Upsert(tracks)
	m.refreshTracks()
	if !m.rankPending || len(m.tracks) != 0 {
		t.Fatal("large ranking did not start asynchronously")
	}
	m.local.Upsert([]domain.Track{{ID: "new", Title: "New"}})
	apply := func() {
		select {
		case f := <-posts:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("ranking worker did not finish")
		}
	}
	apply() // The obsolete result schedules a fresh pass.
	if !m.rankPending {
		t.Fatal("stale ranking was not replaced")
	}
	m.page = "library"
	m.tracks = []domain.Track{{ID: "visible"}}
	apply()
	if m.rankPending || len(m.tracks) != 1 || m.tracks[0].ID != "visible" {
		t.Fatal("background ranking replaced another page")
	}
	m.goPage("home")
	if len(m.tracks) != 1002 {
		t.Fatalf("cached ranking has %d tracks", len(m.tracks))
	}
}

func TestRecommendationsInvalidateOnPreferencesAndListening(t *testing.T) {
	m, err := newModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	a, b := domain.Track{ID: "a", Title: "A"}, domain.Track{ID: "b", Title: "B"}
	m.local.Upsert([]domain.Track{a, b})
	m.refreshTracks()
	if err := m.settings.Update(func(s *preferences.Settings) { s.LikedTrackIDs = []string{"b"} }); err != nil {
		t.Fatal(err)
	}
	m.refreshTracks()
	if m.tracks[0].ID != "b" || !m.tracks[0].Liked {
		t.Fatal("like did not invalidate recommendations")
	}
	if err := m.stats.SetDisliked(b, true); err != nil {
		t.Fatal(err)
	}
	m.refreshTracks()
	if m.tracks[0].ID != "a" || !m.tracks[1].Disliked {
		t.Fatal("feedback did not invalidate recommendations")
	}
}
