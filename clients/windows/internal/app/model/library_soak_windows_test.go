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
)

// TestLargeLibrarySoak exercises asynchronous indexing and ranking without
// audio, network access, or a visible window. The UI callbacks run serially.
func TestLargeLibrarySoak(t *testing.T) {
	raw := os.Getenv("CAOLIS_LIBRARY_SOAK_DURATION")
	if raw == "" {
		t.Skip("set CAOLIS_LIBRARY_SOAK_DURATION to run the large-library soak")
	}
	duration, err := time.ParseDuration(raw)
	if err != nil || duration <= 0 {
		t.Fatalf("invalid duration %q", raw)
	}
	posts, stop := make(chan func(), 16), make(chan struct{})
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
	const count = 6000
	tracks := make([]domain.Track, count)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprintf("id-%06d", i), Title: fmt.Sprintf("Song %06d", i),
			Artist: fmt.Sprintf("Artist %03d", i%200), Path: fmt.Sprintf("fixture-%d.mp3", i)}
	}
	m.Local.Upsert(tracks)
	drain := func() {
		t.Helper()
		deadline := time.NewTimer(30 * time.Second)
		defer deadline.Stop()
		for m.SearchIndexPending || m.SearchRankPending || m.RankPending {
			select {
			case f := <-posts:
				f()
			case <-deadline.C:
				t.Fatal("library worker did not finish")
			}
		}
	}
	m.Page, m.Query = "search", tracks[0].Title
	m.RefreshTracks()
	drain()
	m.Page = "home"
	m.RefreshTracks()
	drain()
	runtime.GC()
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	initialGoroutines := runtime.NumGoroutine()
	random := rand.New(rand.NewPCG(1234, 9876))
	tick, report := time.NewTicker(5*time.Second), time.NewTicker(5*time.Minute)
	defer tick.Stop()
	defer report.Stop()
	end := time.NewTimer(duration)
	defer end.Stop()
	steps := 0
	check := func() {
		runtime.GC()
		var current runtime.MemStats
		runtime.ReadMemStats(&current)
		if current.HeapAlloc > baseline.HeapAlloc+(256<<20) || runtime.NumGoroutine() > initialGoroutines+16 {
			t.Errorf("resource growth at step %d: heap %d MiB, goroutines %d", steps, current.HeapAlloc>>20, runtime.NumGoroutine())
		}
		t.Logf("steps=%d heap=%d MiB goroutines=%d", steps, current.HeapAlloc>>20, runtime.NumGoroutine())
	}
	for {
		select {
		case <-tick.C:
			i := random.IntN(count)
			if steps%6 == 0 {
				tracks[i].Title = fmt.Sprintf("Song %06d revision %d", i, steps)
				m.Local.Upsert(tracks[i : i+1])
			}
			m.Page, m.Query = "search", tracks[i].Title
			m.Results = []domain.Track{{ID: "online", Title: m.Query, Artist: "Remote", StreamURL: "fixture"}}
			m.searchResultsRevision++
			m.RefreshTracks()
			drain()
			found := false
			for _, track := range m.Tracks {
				found = found || track.ID == tracks[i].ID
			}
			if !found {
				t.Fatalf("search lost track %s at step %d", tracks[i].ID, steps)
			}
			m.Page = "home"
			m.RefreshTracks()
			drain()
			if len(m.Tracks) == 0 {
				t.Fatalf("empty recommendations at step %d", steps)
			}
			steps++
		case <-report.C:
			check()
		case <-end.C:
			check()
			return
		}
	}
}
