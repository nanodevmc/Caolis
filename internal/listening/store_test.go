package listening

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestSignalsLearnLocalLanguageAndRecentListening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "listening.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	track := domain.Track{ID: "one", Artist: "Artist", Genre: "Pop", Language: "Russian"}
	if err := store.RecordPlay(track, now); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordPlay(track, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordSkip(track); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	signals := reopened.Signals(now)
	if signals.LanguagePlays["russian"] != 2 || signals.ArtistPlays["artist"] != 2 || signals.TrackSkips["one"] != 1 {
		t.Fatalf("local preference signals were not restored: %#v", signals)
	}
	if !signals.RecentTracks["one"] || reopened.Stats("one").PlayCount != 2 {
		t.Fatalf("recent play data was not restored: %#v", signals)
	}
}

func TestRecordPlayRequiresTrackIdentity(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "listening.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RecordPlay(domain.Track{}, time.Now()); err == nil {
		t.Fatal("expected an empty track ID to be rejected")
	}
}

func TestDislikePersistsWithoutRewritingHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	track := domain.Track{ID: "a", Artist: "Artist", Genre: "Rock", Language: "Russian"}
	if err := store.RecordPlay(track, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDisliked(track, true); err != nil {
		t.Fatal(err)
	}
	store, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Signals(time.Now()); len(got.Disliked) != 1 || got.TrackPlays["a"] != 1 {
		t.Fatalf("unexpected feedback: %+v", got)
	}
	if err := store.SetDisliked(track, false); err != nil {
		t.Fatal(err)
	}
	if got := store.Signals(time.Now()); len(got.Disliked) != 0 || got.TrackPlays["a"] != 1 {
		t.Fatalf("feedback was not reversible: %+v", got)
	}
}
