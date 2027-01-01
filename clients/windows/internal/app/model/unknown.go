package model

import (
	"context"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

// These public catalog queries are independent of listening history and ratings.
var unknownQueries = [][]string{
	{"ambient", "synthwave", "techno"},
	{"jazz", "soul", "bossa nova"},
	{"bluegrass", "folk", "chanson"},
	{"salsa", "afrobeat", "reggae"},
	{"shoegaze", "post rock", "metal"},
	{"baroque", "sitar", "chamber music"},
	{"hip hop", "trip hop", "funk"},
}

func unknownSearches() []string {
	var queries []string
	for _, family := range rand.Perm(len(unknownQueries))[:4] {
		choices := unknownQueries[family]
		queries = append(queries, choices[rand.IntN(len(choices))])
	}
	return queries
}

// collectUnknown publishes the first useful catalog results promptly while
// allowing a short window for other providers to contribute.
func collectUnknown(ctx context.Context, queries []string, settle time.Duration, search func(context.Context, string, string) ([]domain.Track, error)) []domain.Track {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	sources := []string{"zaycev", "audius", "archive", "commons"}
	results := make(chan []domain.Track, len(queries)*len(sources))
	for _, query := range queries {
		for _, source := range sources {
			go func(query, source string) {
				tracks, _ := search(ctx, query, source)
				results <- tracks
			}(query, source)
		}
	}
	var tracks []domain.Track
	var timer *time.Timer
	var deadline <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for remaining := len(queries) * len(sources); remaining > 0; remaining-- {
		select {
		case part := <-results:
			tracks = append(tracks, part...)
			if len(part) > 0 && timer == nil {
				timer = time.NewTimer(settle)
				deadline = timer.C
			}
		case <-deadline:
			return tracks
		case <-ctx.Done():
			return tracks
		}
	}
	return tracks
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
		t.ExplorationOnly = true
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
// An unavailable catalog does not fall back to the listener's library.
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
		candidates := collectUnknown(timeout, unknownSearches(), 2*time.Second, m.Remote.SearchSource)
		if ctx.Err() != nil {
			return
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
