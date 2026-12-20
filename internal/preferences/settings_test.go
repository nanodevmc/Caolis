package preferences

import (
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestOpenCreatesAccountFreeDefaults(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	got := store.Snapshot()
	if got.Theme != "dark-lime" || got.Language != "en" || got.Animations != "on" || got.Volume != 0.75 || !got.HideToTrayOnClose || !got.KeepRecommendations {
		t.Fatalf("unexpected defaults: %#v", got)
	}
	if len(got.MusicFolders) != 0 || len(got.QuickActions) == 0 {
		t.Fatalf("expected empty folders and configured quick actions: %#v", got)
	}
}

func TestArtistRatingsPersistAndSnapshotsAreIndependent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) {
		s.ArtistRatings = map[string]int{" Artist ": 1, "Other": -1, "invalid": 5}
	}); err != nil {
		t.Fatal(err)
	}
	snapshot := store.SnapshotPreferences()
	snapshot.ArtistRatings["artist"] = -1
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"artist": 1, "other": -1}
	if got := reopened.SnapshotPreferences().ArtistRatings; !reflect.DeepEqual(got, want) {
		t.Fatalf("ratings = %v, want %v", got, want)
	}
	if got := store.SnapshotPreferences().ArtistRatings; !reflect.DeepEqual(got, want) {
		t.Fatalf("snapshot modified store: %v", got)
	}
}

func TestAnimationModePersistsAndRejectsInvalidValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) { s.Animations = "system" }); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) { s.Animations = "invalid" }); err == nil {
		t.Fatal("accepted invalid animation mode")
	}
	reopened, err := Open(path)
	if err != nil || reopened.SnapshotPreferences().Animations != "system" {
		t.Fatalf("animation setting did not persist: %v", err)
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

func TestSettingsSnapshotsAndFailedUpdatesDoNotShareSlices(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	features := []float32{0.25}
	if err := store.Update(func(s *Settings) {
		s.TrackFeatures = map[string][]float32{"track": features}
		s.SavedOnlineTracks = []domain.Track{{ID: "track", Artists: []string{"Artist"}, Artwork: []byte{1}, AudioFeatures: features}}
	}); err != nil {
		t.Fatal(err)
	}
	features[0] = 9
	copy := store.Snapshot()
	copy.TrackFeatures["track"][0] = 8
	copy.SavedOnlineTracks[0].Artists[0] = "Changed"
	copy.SavedOnlineTracks[0].Artwork[0] = 2
	copy.SavedOnlineTracks[0].AudioFeatures[0] = 7
	if err := store.Update(func(s *Settings) {
		s.TrackFeatures["track"][0] = 6
		s.Language = "invalid"
	}); err == nil {
		t.Fatal("expected invalid update to fail")
	}
	got := store.Snapshot()
	if got.TrackFeatures["track"][0] != 0.25 || got.SavedOnlineTracks[0].Artists[0] != "Artist" || got.SavedOnlineTracks[0].Artwork[0] != 1 || got.SavedOnlineTracks[0].AudioFeatures[0] != 0.25 {
		t.Fatalf("settings were mutated through an alias: %+v", got)
	}
}

func BenchmarkSettingsSnapshot(b *testing.B) {
	s := &Store{settings: Default()}
	s.settings.TrackFeatures = make(map[string][]float32, 1500)
	for i := 0; i < 1500; i++ {
		s.settings.TrackFeatures[fmt.Sprint(i)] = make([]float32, 128)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.Snapshot()
	}
}

func TestPreferencesSnapshotOmitsLibraryDataAndIsIndependent(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) {
		s.Language = "ru"
		s.QuickActions = []string{"like"}
		s.TrackFeatures = map[string][]float32{"track": {0.5}}
		s.SavedOnlineTracks = []domain.Track{{ID: "track"}}
	}); err != nil {
		t.Fatal(err)
	}
	p := store.SnapshotPreferences()
	if p.Language != "ru" || p.TrackFeatures != nil || p.SavedOnlineTracks != nil {
		t.Fatalf("unexpected preferences snapshot: %+v", p)
	}
	p.QuickActions[0] = "queue"
	full := store.Snapshot()
	if full.QuickActions[0] != "like" || full.TrackFeatures["track"][0] != 0.5 || len(full.SavedOnlineTracks) != 1 {
		t.Fatal("preferences snapshot changed the store")
	}
}

func BenchmarkPreferencesSnapshot(b *testing.B) {
	s := &Store{settings: Default()}
	s.settings.TrackFeatures = make(map[string][]float32, 1500)
	for i := 0; i < 1500; i++ {
		s.settings.TrackFeatures[fmt.Sprint(i)] = make([]float32, 128)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.SnapshotPreferences()
	}
}

func TestReadersSeeCommittedSettingsDuringSlowUpdate(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- store.Update(func(s *Settings) {
			s.Language = "ru"
			close(entered)
			<-release
		})
	}()
	<-entered
	read := make(chan string, 1)
	go func() { read <- store.SnapshotPreferences().Language }()
	select {
	case lang := <-read:
		if lang != "en" {
			t.Errorf("uncommitted value: %q", lang)
		}
	case <-time.After(2 * time.Second):
		t.Error("reader blocked on an update")
	}
	close(release)
	if err := <-done; err != nil || store.SnapshotPreferences().Language != "ru" {
		t.Fatalf("update failed: %v", err)
	}
}

func TestConcurrentUpdatesAreSerialized(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := store.Update(func(s *Settings) { s.AudioProfileSamples++ }); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := store.SnapshotPreferences().AudioProfileSamples; got != 12 {
		t.Fatalf("lost update: %d", got)
	}
}

func TestTrackFeaturesReturnsAnIndependentSlice(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(s *Settings) { s.TrackFeatures = map[string][]float32{"song": {1, 2}} }); err != nil {
		t.Fatal(err)
	}
	features := store.TrackFeatures("song")
	features[0] = 9
	if got := store.TrackFeatures("song"); len(got) != 2 || got[0] != 1 {
		t.Fatalf("feature data was modified: %v", got)
	}
	if got := store.TrackFeatures("missing"); len(got) != 0 {
		t.Fatalf("unexpected features: %v", got)
	}
}
