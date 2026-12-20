//go:build windows

package model

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
)

// TestWindowsModelSoak exercises UI-thread state and disk writers with a
// deterministic workload. It never opens an audio device or a network source.
func TestWindowsModelSoak(t *testing.T) {
	raw := os.Getenv("CAOLIS_MODEL_SOAK_DURATION")
	if raw == "" {
		t.Skip("set CAOLIS_MODEL_SOAK_DURATION to run the model soak")
	}
	duration, err := time.ParseDuration(raw)
	if err != nil || duration <= 0 {
		t.Fatalf("invalid duration %q", raw)
	}
	posts, stop := make(chan func(), 4096), make(chan struct{})
	post := func(f func()) {
		select {
		case posts <- f:
		case <-stop:
		}
	}
	m, err := NewModel(t.TempDir(), post, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		m.Closing = true
		close(stop)
		m.SettingsWriter.Close()
		m.StatsWriter.Close()
		m.SessionWriter.Close()
	}()
	tracks := make([]domain.Track, 120)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprintf("track-%d", i), Title: fmt.Sprintf("Track %03d", i),
			Artist: fmt.Sprintf("Artist %d", i%12), Language: []string{"ru", "en"}[i%2], Path: "fixture.mp3"}
	}
	m.Local.Upsert(tracks)
	if err := m.Queue.Replace(tracks, tracks[0].ID); err != nil {
		t.Fatal(err)
	}
	m.Queue.TogglePlayback()
	m.ActiveTrack, m.HasActive = tracks[0], true
	random := rand.New(rand.NewPCG(1234, 5678))
	pages := []string{"home", "library", "liked", "queue", "settings", "profile", "wave", "themes"}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	report := time.NewTicker(5 * time.Minute)
	defer report.Stop()
	end := time.NewTimer(duration)
	defer end.Stop()
	runtime.GC()
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	initialGoroutines := runtime.NumGoroutine()
	steps := 0
	check := func() {
		runtime.GC()
		var current runtime.MemStats
		runtime.ReadMemStats(&current)
		if current.HeapAlloc > baseline.HeapAlloc+(96<<20) || runtime.NumGoroutine() > initialGoroutines+16 {
			t.Errorf("resource growth at step %d: heap %d MiB, goroutines %d", steps, current.HeapAlloc>>20, runtime.NumGoroutine())
		}
		t.Logf("steps=%d heap=%d MiB goroutines=%d", steps, current.HeapAlloc>>20, runtime.NumGoroutine())
	}
	for {
		select {
		case f := <-posts:
			f()
		case <-tick.C:
			track := tracks[random.IntN(len(tracks))]
			switch steps % 10 {
			case 0:
				m.Like(track)
			case 1:
				m.Dislike(track)
			case 2:
				m.WriteSetting(func(s *preferences.Settings) {
					if s.Theme == "dark-lime" {
						s.Theme = "dark-ocean"
					} else {
						s.Theme = "dark-lime"
					}
				}, nil)
			case 3:
				_, _ = m.Queue.Next()
			case 4:
				_, _ = m.Queue.Previous()
			case 5:
				m.GoPage(pages[random.IntN(len(pages))])
			case 6:
				m.writeStats(func() error { return m.Stats.RecordPlay(track, time.Now()) }, nil)
			case 7:
				status := m.Queue.Status()
				m.Queue.SetOptions(status.Repeat, !status.Shuffle)
			case 8:
				m.Queue.SetPosition(m.Queue.Status().CurrentID, float64(random.IntN(240)))
			case 9:
				m.Save()
			}
			state := m.Queue.Snapshot()
			if state.CurrentIndex < 0 || state.CurrentIndex >= len(state.Queue) || state.Queue[state.CurrentIndex].ID != state.CurrentID {
				t.Fatalf("invalid queue at step %d: %+v", steps, state)
			}
			m.ActiveTrack = state.Queue[state.CurrentIndex]
			steps++
		case <-report.C:
			check()
		case <-end.C:
			check()
			return
		}
	}
}
