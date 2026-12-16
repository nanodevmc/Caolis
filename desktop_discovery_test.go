package main

import (
	"encoding/base64"
	"encoding/binary"
	"math"
	"path/filepath"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
)

func testDesktopService(t *testing.T, dir string) *AppService {
	t.Helper()
	settings, err := preferences.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	history, err := listening.Open(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	catalog := library.NewCatalog()
	catalog.Merge([]domain.Track{{ID: "local", Title: "Local", Artist: "Artist"}})
	return NewAppService(settings, catalog, player.NewQueue(), history, filepath.Join(dir, "art"))
}

func TestOnlineLikeSurvivesRestartAndSelectionKeepsOrder(t *testing.T) {
	dir := t.TempDir()
	s := testDesktopService(t, dir)
	s.registerOnline([]domain.Track{{ID: "zaycev-1", Title: "Online", Artist: "Artist",
		DurationSeconds: 100, StreamURL: "zaycev://track/1", ArtworkURL: "https://zaycev.net/cover.jpg"}})
	if liked, err := s.ToggleLike("zaycev-1"); err != nil || !liked {
		t.Fatalf("like: %v %v", liked, err)
	}
	s = testDesktopService(t, dir)
	likes := s.GetLikedTracks()
	if len(likes) != 1 || likes[0].ID != "zaycev-1" || !likes[0].Liked || likes[0].ArtworkURL != "/online-art/zaycev-1" {
		t.Fatalf("restored likes: %+v", likes)
	}
	if _, err := s.PlaySelection("zaycev-1", []string{"local", "zaycev-1", "local", "missing"}); err != nil {
		t.Fatal(err)
	}
	queue := s.GetPlayerState()
	if len(queue.Queue) != 2 || queue.Queue[0].ID != "local" || queue.CurrentID != "zaycev-1" {
		t.Fatalf("queue: %+v", queue)
	}
	if liked, err := s.ToggleLike("zaycev-1"); err != nil || liked {
		t.Fatalf("unlike: %v %v", liked, err)
	}
	if len(s.GetLikedTracks()) != 0 {
		t.Fatal("unliked track remains saved")
	}
}

func TestProfileImportRequiresCorrectCode(t *testing.T) {
	s := testDesktopService(t, t.TempDir())
	qr, err := profile.EncryptQR(`{"schema":"caolis-profile/v1","profileName":"Test","languagePlays":{"Russian":4}}`)
	if err != nil {
		t.Fatal(err)
	}
	wrong := "00000000"
	if wrong == qr.Code {
		wrong = "11111111"
	}
	if err := s.ImportProfileBundle(qr.Payload, wrong); err == nil {
		t.Fatal("wrong code accepted")
	}
	if s.GetSettings().ProfileName != "" {
		t.Fatal("failed import changed settings")
	}
	if err := s.ImportProfileBundle(qr.Payload, qr.Code); err != nil {
		t.Fatal(err)
	}
	if s.GetSettings().ProfileName != "Test" || s.GetProfileStats().LanguagePlays["russian"] != 4 {
		t.Fatal("profile not imported")
	}
}

func TestAudioFeaturesAreBoundedAndPersisted(t *testing.T) {
	dir := t.TempDir()
	s := testDesktopService(t, dir)
	const rate = 8000
	raw := make([]byte, rate*4)
	for i := 0; i < rate; i++ {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(float32(math.Sin(2*math.Pi*440*float64(i)/rate)*0.4)))
	}
	sample := base64.StdEncoding.EncodeToString(raw)
	if err := s.RecordAudioFeatures("local", "invalid", rate); err == nil {
		t.Fatal("invalid sample accepted")
	}
	if err := s.RecordAudioFeatures("local", sample, rate); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordAudioFeatures("local", sample, rate); err != nil {
		t.Fatal(err)
	}
	settings := s.GetSettings()
	if len(settings.TrackFeatures["local"]) != 128 || len(settings.AudioProfile) != 128 || settings.AudioProfileSamples != 1 {
		t.Fatalf("features: count=%d samples=%d", len(settings.AudioProfile), settings.AudioProfileSamples)
	}
	if len(testDesktopService(t, dir).GetSettings().TrackFeatures["local"]) != 128 {
		t.Fatal("features were not persisted")
	}
}
