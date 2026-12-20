package listening

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestEarlySkipWeight(t *testing.T) {
	for _, tc := range []struct{ seconds, duration, want float64 }{
		{0, 180, 1}, {5, 180, 1}, {10, 180, .5}, {14, 180, .1},
		{15, 180, 0}, {40, 180, 0}, {8, 10, 0}, {-1, 180, 0},
		{math.NaN(), 180, 0}, {math.Inf(1), 180, 0},
	} {
		if got := EarlySkipWeight(tc.seconds, tc.duration); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("weight(%v, %v) = %v, want %v", tc.seconds, tc.duration, got, tc.want)
		}
	}
}

func TestSessionExcludesPausesAndRecordsOnce(t *testing.T) {
	now := time.Now()
	var s Session
	s.Start("a", true, now)
	s.SetPlaying(false, now.Add(5*time.Second))
	if got := s.TakeSkip("a", 100, now.Add(time.Minute)); got != 0 {
		t.Fatalf("paused skip = %v", got)
	}
	s.SetPlaying(true, now.Add(time.Minute))
	if got := s.TakeSkip("a", 100, now.Add(65*time.Second)); got != .5 {
		t.Fatalf("active time weight = %v", got)
	}
	if got := s.TakeSkip("a", 100, now.Add(66*time.Second)); got != 0 {
		t.Fatalf("duplicate skip = %v", got)
	}
	s.Start("b", true, now.Add(70*time.Second))
	if got := s.TakeSkip("a", 100, now.Add(71*time.Second)); got != 0 {
		t.Fatalf("wrong track = %v", got)
	}
}

func TestEarlySkipsPersistAndAggregateCredits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "listening.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	track := domain.Track{ID: "a", Artists: []string{"First", "Guest"}, Genre: " Rock "}
	for _, w := range []float64{1, .5, 1} {
		if err := s.RecordEarlySkip(track, w); err != nil {
			t.Fatal(err)
		}
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	signals := s.Signals(time.Now())
	if signals.EarlyTrackSkips["a"] != 2.5 || signals.EarlyGenreSkips["rock"] != 2.5 ||
		signals.EarlyArtistSkips["first"] != 2.5 || signals.EarlyArtistSkips["guest"] != 2.5 {
		t.Fatalf("unexpected signals: %+v", signals)
	}
}
