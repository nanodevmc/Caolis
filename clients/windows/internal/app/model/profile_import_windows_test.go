//go:build windows

package model

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
)

func TestImportedAudioProfileSurvivesNextMeasurement(t *testing.T) {
	settings, err := preferences.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.Update(func(s *preferences.Settings) {
		s.AudioProfile = make([]float32, audiofeatures.FeatureCount)
		s.AudioProfileSamples = 100
	}); err != nil {
		t.Fatal(err)
	}
	m := &Model{Settings: settings, Post: func(f func()) { f() }}
	features := make([]float32, audiofeatures.FeatureCount)
	for i := range features {
		features[i] = 0.25
	}
	raw, err := (profile.Bundle{AudioFeatures: features}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	qr, err := profile.EncryptQR(raw)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	m.ImportProfile(qr.Payload, qr.Code, func(err error) { done <- err })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Minute):
		t.Fatal("profile import timed out")
	}
	imported := settings.Snapshot()
	if imported.AudioProfileSamples != 1 || len(imported.AudioProfile) != audiofeatures.FeatureCount {
		t.Fatalf("imported profile: samples=%d features=%d", imported.AudioProfileSamples, len(imported.AudioProfile))
	}
	next := make([]float32, audiofeatures.FeatureCount)
	for i := range next {
		next[i] = 0.75
	}
	recordAudioProfile(&imported, next)
	if imported.AudioProfileSamples != 2 || imported.AudioProfile[0] != 0.5 {
		t.Fatalf("imported profile was not blended: samples=%d value=%v", imported.AudioProfileSamples, imported.AudioProfile[0])
	}
}

func TestLegacyAudioProfileWithoutSampleCountIsPreserved(t *testing.T) {
	previous := make([]float32, audiofeatures.FeatureCount)
	next := make([]float32, audiofeatures.FeatureCount)
	for i := range previous {
		previous[i], next[i] = 0.25, 0.75
	}
	settings := preferences.Settings{AudioProfile: previous}
	recordAudioProfile(&settings, next)
	if settings.AudioProfileSamples != 2 || settings.AudioProfile[0] != 0.5 {
		t.Fatalf("legacy profile was discarded: samples=%d value=%v", settings.AudioProfileSamples, settings.AudioProfile[0])
	}
}
