package main

import (
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
)

func TestPlaybackSessionRestoresResolvedQueuePaused(t *testing.T) {
	dir := t.TempDir()
	settings, err := preferences.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	history, err := listening.Open(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	catalog := library.NewCatalog()
	catalog.Merge([]domain.Track{{ID: "a", Title: "A", Path: "a.mp3"}, {ID: "b", Title: "B", Path: "b.mp3", DurationSeconds: 100}})
	newService := func() *AppService {
		s := NewAppService(settings, catalog, player.NewQueue(), history, filepath.Join(dir, "art"))
		s.enablePlaybackSession(filepath.Join(dir, "session.json"))
		return s
	}
	service := newService()
	if _, err := service.PlaySelection("b", []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	service.SetPlaybackOptions(true, false)
	service.SavePlaybackPosition("b", 31.25)
	reopened := newService()
	reopened.restorePlaybackSession()
	state := reopened.GetPlayerState()
	if state.CurrentID != "b" || state.Position != 31.25 || state.IsPlaying || !state.Repeat || len(state.Queue) != 2 || state.Queue[1].Path != "b.mp3" {
		t.Fatalf("unexpected restored state: %+v", state)
	}
}

func TestDislikedTrackIsExcludedFromWaveAndCanBeRestored(t *testing.T) {
	dir := t.TempDir()
	settings, err := preferences.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	history, err := listening.Open(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	catalog := library.NewCatalog()
	catalog.Merge([]domain.Track{{ID: "a", Title: "A", Artist: "Artist"}, {ID: "b", Title: "B"}})
	service := NewAppService(settings, catalog, player.NewQueue(), history, filepath.Join(dir, "art"))
	if err := service.SetTrackDisliked("a", true); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PlayWave([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if state := service.GetPlayerState(); len(state.Queue) != 1 || state.CurrentID != "b" {
		t.Fatalf("%+v", state)
	}
	if err := service.SetTrackDisliked("a", false); err != nil {
		t.Fatal(err)
	}
	if got := service.GetRecommendations(); len(got) != 2 {
		t.Fatalf("feedback not removed: %+v", got)
	}
}

func TestDislikeRemovesCurrentTrackFromActiveWave(t *testing.T) {
	dir := t.TempDir()
	settings, err := preferences.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	history, err := listening.Open(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	catalog := library.NewCatalog()
	catalog.Merge([]domain.Track{{ID: "a"}, {ID: "b"}})
	service := NewAppService(settings, catalog, player.NewQueue(), history, filepath.Join(dir, "art"))
	service.enablePlaybackSession(filepath.Join(dir, "session.json"))
	if _, err := service.PlayWave([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if err := service.SetTrackDisliked("a", true); err != nil {
		t.Fatal(err)
	}
	if got := service.GetPlayerState(); got.CurrentID != "b" || len(got.Queue) != 1 || !got.IsPlaying {
		t.Fatalf("%+v", got)
	}
	if err := service.SetTrackDisliked("b", true); err != nil {
		t.Fatal(err)
	}
	if got := service.GetPlayerState(); got.CurrentID != "" || got.IsPlaying || len(got.Queue) != 0 {
		t.Fatalf("%+v", got)
	}
	reopened := NewAppService(settings, catalog, player.NewQueue(), history, filepath.Join(dir, "art"))
	reopened.enablePlaybackSession(filepath.Join(dir, "session.json"))
	reopened.restorePlaybackSession()
	if got := reopened.GetPlayerState(); len(got.Queue) != 0 {
		t.Fatalf("old queue restored: %+v", got)
	}
}
