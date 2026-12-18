package listening

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestMonthlySummariesAndSnapshotIsolation(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := domain.Track{ID: "a", Artist: "Artist", Language: "ru"}
	b := domain.Track{ID: "b", Artist: "Other", Language: "en"}
	jan := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	for _, p := range []struct {
		track domain.Track
		at    time.Time
	}{{a, jan}, {a, jan}, {b, jan}, {a, jan.AddDate(0, 1, 0)}} {
		if err := s.RecordPlay(p.track, p.at); err != nil {
			t.Fatal(err)
		}
	}
	stats := s.Stats("a")
	stats.MonthlyPlays["2026-01"] = 999
	months := s.MonthlySummaries()
	if len(months) != 2 || months[0].Month != "2026-02" || months[1].Plays != 3 || months[1].Tracks != 2 || months[1].Artists["artist"] != 2 {
		t.Fatalf("unexpected summaries: %+v", months)
	}
}
