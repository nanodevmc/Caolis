package preferences

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestOpenCreatesAccountFreeDefaults(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	got := store.Snapshot()
	if got.Theme != "dark-lime" || got.Language != "en" || got.Volume != 0.75 || !got.HideToTrayOnClose || !got.KeepRecommendations {
		t.Fatalf("unexpected defaults: %#v", got)
	}
	if len(got.MusicFolders) != 0 || len(got.QuickActions) == 0 {
		t.Fatalf("expected empty folders and configured quick actions: %#v", got)
	}
}

func TestSettingsPersistAcrossOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	wantFolders := []string{"C:/Music"}
	wantActions := []string{"next", "like"}
	if err := store.Update(func(s *Settings) {
		s.MusicFolders = wantFolders
		s.QuickActions = wantActions
		s.Volume = 0.4
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.Snapshot()
	if !reflect.DeepEqual(got.MusicFolders, wantFolders) || !reflect.DeepEqual(got.QuickActions, wantActions) || got.Volume != 0.4 {
		t.Fatalf("reopened settings differ: %#v", got)
	}
	if err := reopened.Update(func(s *Settings) { s.Language = "ru" }); err != nil {
		t.Fatal(err)
	}
	localized, err := Open(path)
	if err != nil || localized.Snapshot().Language != "ru" {
		t.Fatalf("language did not persist: settings=%#v err=%v", localized.Snapshot(), err)
	}
}

func TestUpdateRejectsUnsupportedLanguage(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) { s.Language = "fr" }); err == nil {
		t.Fatal("expected unsupported language to be rejected")
	}
	if got := store.Snapshot().Language; got != "en" {
		t.Fatalf("invalid update changed language to %q", got)
	}
}

func TestThemeCanBeChangedAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) { s.Theme = "dark-ocean" }); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil || reopened.Snapshot().Theme != "dark-ocean" {
		t.Fatalf("theme did not persist: settings=%#v err=%v", reopened.Snapshot(), err)
	}
	if err := reopened.Update(func(s *Settings) { s.Theme = "neon" }); err == nil {
		t.Fatal("expected unsupported theme to be rejected")
	}
}

func TestUpdateRejectsInvalidVolumeWithoutChangingState(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) { s.Volume = 1.1 }); err == nil {
		t.Fatal("expected invalid volume to be rejected")
	}
	if got := store.Snapshot().Volume; got != 0.75 {
		t.Fatalf("invalid update changed stored volume to %v", got)
	}
}
