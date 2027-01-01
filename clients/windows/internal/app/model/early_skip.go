package model

import (
	"log"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
)

func (m *Model) recordEarlySkip(track domain.Track) {
	if m.Stats == nil || track.ExplorationOnly {
		return
	}
	weight := m.listen.TakeSkip(track.ID, m.Duration, time.Now())
	if weight == 0 {
		return
	}
	m.writeStats(func() error { return m.Stats.RecordEarlySkip(track, weight) }, func(err error) {
		if err != nil {
			log.Printf("record early skip: %v", err)
			return
		}
		if m.Wave {
			m.refreshRecommendations()
		}
		m.RefreshTracks()
		m.Changed()
	})
}
