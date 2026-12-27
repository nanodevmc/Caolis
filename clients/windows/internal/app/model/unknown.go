package model

import (
	"context"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

// These public catalog queries are independent of listening history and ratings.
var unknownQueries = []string{
	"ambient", "jazz", "salsa", "bluegrass", "afrobeat", "baroque",
	"shoegaze", "dub", "flamenco", "synthwave", "folk", "bossa nova",
	"post rock", "soul", "sitar", "techno", "reggae", "chanson",
}

// unknownMix gives each performer a turn before repeating one. Explicitly
// blocked tracks remain excluded by PlayAt and by the supplied predicate.
func unknownMix(tracks []domain.Track, blocked func(string) bool) []domain.Track {
	var groups [][]domain.Track
	index := map[string]int{}
	seen := map[string]bool{}
	songs := map[string]bool{}
	for _, i := range rand.Perm(len(tracks)) {
		t := tracks[i]
		if t.ID == "" || seen[t.ID] || t.Preview || (t.Path == "" && t.StreamURL == "") ||
			(t.DurationSeconds > 0 && t.DurationSeconds < 35) || blocked(t.ID) {
			continue
		}
		seen[t.ID] = true
		artist := strings.ToLower(strings.TrimSpace(t.Artist))
		if names := domain.ArtistNames(t); len(names) > 0 {
			artist = strings.ToLower(names[0])
		}
		// Different providers can return the same recording with different IDs.
		// Keep one copy so a discovery queue does not repeat the same song.
		title := strings.ToLower(strings.Join(strings.Fields(domain.TrackSearchTitle(t.Title)), " "))
		song := title + "|" + artist
		if title != "" && artist != "" && songs[song] {
			continue
		}
		if title != "" && artist != "" {
			songs[song] = true
		}
		if artist == "" {
			artist = t.ID
		}
		g, ok := index[artist]
		if !ok {
			g = len(groups)
			index[artist] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], t)
	}
	result := make([]domain.Track, 0, min(64, len(tracks)))
	for round := 0; len(result) < 64; round++ {
		added := false
		for _, group := range groups {
			if round < len(group) {
				result = append(result, group[round])
				added = true
				if len(result) == 64 {
					break
				}
			}
		}
		if !added {
			break
		}
	}
	return result
}

// CancelUnknown stops a pending discovery before another playback action.
// It must be called on the model's UI thread.
func (m *Model) CancelUnknown() {
	if m.unknownCancel == nil {
		return
	}
	m.unknownCancel()
	m.unknownCancel = nil
	m.Notice = ""
	if !m.Closing && m.Changed != nil {
		m.Changed()
	}
}

// PlayUnknown discovers a fresh mix without consulting taste or play counts.
// If the network is unavailable, the local library is shuffled in the same way.
func (m *Model) PlayUnknown() {
	if m.Closing {
		return
	}
	m.CancelUnknown()
	ctx, cancel := context.WithCancel(context.Background())
	m.unknownCancel = cancel
	loadID := m.loadID
	m.Notice = localize.Translate("loading", m.Settings.SnapshotPreferences().Language)
	m.Changed()
	go func() {
		timeout, stop := context.WithTimeout(ctx, 22*time.Second)
		defer stop()
		queries := rand.Perm(len(unknownQueries))[:4]
		results := make([][]domain.Track, len(queries))
		var workers sync.WaitGroup
		for i, q := range queries {
			workers.Add(1)
			go func(i, q int) {
				defer workers.Done()
				results[i], _ = m.Remote.Search(timeout, unknownQueries[q])
			}(i, q)
		}
		workers.Wait()
		var candidates []domain.Track
		for _, list := range results {
			candidates = append(candidates, list...)
		}
		m.Post(func() {
			if m.Closing || ctx.Err() != nil {
				return
			}
			cancel()
			m.unknownCancel = nil
			m.Notice = ""
			if m.loadID != loadID {
				m.Changed()
				return
			}
			mix := unknownMix(candidates, m.Stats.IsDisliked)
			if len(mix) == 0 {
				mix = unknownMix(m.Local.All(), m.Stats.IsDisliked)
			}
			if len(mix) == 0 {
				m.Notice = localize.Translate("searchFailed", m.Settings.SnapshotPreferences().Language)
				m.Changed()
				return
			}
			m.Wave, m.WaveArtists = false, nil
			m.Queue.SetOptions(false, false)
			m.Play(mix[0], mix)
			m.GoPage("queue")
		})
	}()
}
