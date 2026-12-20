//go:build windows

package model

import (
	"fmt"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
)

// Representative large library with a populated audio profile and feature cache.
func BenchmarkRefreshLargeLibrary(b *testing.B) {
	posts := make(chan func(), 4)
	m, err := NewModel(b.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		b.Fatal(err)
	}
	tracks := make([]domain.Track, 10000)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Track %05d", i), Artist: fmt.Sprintf("Artist %03d", i%200), Path: fmt.Sprintf("%d.mp3", i)}
	}
	m.Local.Merge(tracks)
	if err := m.Settings.Update(func(s *preferences.Settings) {
		s.TrackFeatures = make(map[string][]float32, 1500)
		for i := 0; i < 1500; i++ {
			s.TrackFeatures[tracks[i].ID] = make([]float32, audiofeatures.FeatureCount)
		}
		s.AudioProfile = make([]float32, audiofeatures.FeatureCount)
	}); err != nil {
		b.Fatal(err)
	}
	for _, page := range []string{"search", "home", "settings"} {
		b.Run(page, func(b *testing.B) {
			m.Page, m.Query = page, "Artist 123"
			// Measure steady-state updates after the catalog index is built.
			m.RefreshTracks()
			for m.RankPending || m.SearchIndexPending || m.SearchRankPending {
				select {
				case f := <-posts:
					f()
				case <-time.After(30 * time.Second):
					b.Fatal("recommendation worker did not finish")
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				m.RefreshTracks()
			}
		})
	}
}
