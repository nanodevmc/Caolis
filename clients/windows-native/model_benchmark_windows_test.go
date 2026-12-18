//go:build windows

package main

import (
	"fmt"
	"testing"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
)

// Representative large library with a populated audio profile and feature cache.
func BenchmarkRefreshLargeLibrary(b *testing.B) {
	m, err := newModel(b.TempDir(), func(f func()) { f() }, func() {})
	if err != nil {
		b.Fatal(err)
	}
	tracks := make([]domain.Track, 10000)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Track %05d", i), Artist: fmt.Sprintf("Artist %03d", i%200), Path: fmt.Sprintf("%d.mp3", i)}
	}
	m.local.Merge(tracks)
	if err := m.settings.Update(func(s *preferences.Settings) {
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
			m.page, m.query = page, "Artist 123"
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				m.refreshTracks()
			}
		})
	}
}
