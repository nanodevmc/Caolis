package listening

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
)

func TestExplorationPlaysDoNotTrainTaste(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "stats.json"))
	if err != nil {
		t.Fatal(err)
	}
	track := domain.Track{ID: "a", Artist: "Artist", Genre: "Rock", Language: "ru", ExplorationOnly: true}
	if err := s.RecordPlay(track, time.Now()); err != nil {
		t.Fatal(err)
	}
	signals := s.Signals(time.Now())
	if signals.TrackPlays["a"] != 1 || len(signals.ArtistPlays) != 0 || len(signals.GenrePlays) != 0 {
		t.Fatalf("exploration affected taste: %+v", signals)
	}
	track.ExplorationOnly = false
	if err := s.RecordPlay(track, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := s.Signals(time.Now()).ArtistPlays["artist"]; got != 1 {
		t.Fatalf("ordinary play count = %d, want 1", got)
	}
}
