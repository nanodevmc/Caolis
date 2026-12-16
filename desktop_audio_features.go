package main

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"slices"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
)

func effectiveAudioProfile(settings preferences.Settings, imported profile.Bundle) []float32 {
	if len(settings.AudioProfile) == audiofeatures.FeatureCount {
		return settings.AudioProfile
	}
	return imported.AudioFeatures
}

// RecordAudioFeatures extracts the same 128 log-frequency bands used on Android.
// The renderer supplies a bounded sample of the audio that is actually playing.
func (s *AppService) RecordAudioFeatures(id, encoded string, sampleRate int) error {
	if sampleRate < 8000 || sampleRate > 192000 || len(encoded) > 4_100_000 {
		return errors.New("invalid audio sample")
	}
	if _, ok := s.getTrack(id); !ok {
		return errors.New("track was not found")
	}
	if len(s.settings.Snapshot().TrackFeatures[id]) == audiofeatures.FeatureCount {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw)%4 != 0 || len(raw) < 2048*4 || len(raw)/4 > sampleRate*4 {
		return errors.New("invalid audio sample")
	}
	samples := make([]float32, len(raw)/4)
	for i := range samples {
		samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
		if math.IsNaN(float64(samples[i])) || math.IsInf(float64(samples[i]), 0) || math.Abs(float64(samples[i])) > 2 {
			return errors.New("invalid audio sample")
		}
	}
	features := audiofeatures.Extract(samples, sampleRate)
	if len(features) != audiofeatures.FeatureCount {
		return errors.New("audio sample contains no usable signal")
	}
	if err := s.settings.Update(func(settings *preferences.Settings) {
		if settings.TrackFeatures == nil {
			settings.TrackFeatures = make(map[string][]float32)
		}
		if len(settings.TrackFeatures[id]) == audiofeatures.FeatureCount {
			return
		}
		if len(settings.TrackFeatures) >= 1500 {
			for key := range settings.TrackFeatures {
				delete(settings.TrackFeatures, key)
				break
			}
		}
		settings.TrackFeatures[id] = slices.Clone(features)
		count := min(settings.AudioProfileSamples, 100)
		if len(settings.AudioProfile) != audiofeatures.FeatureCount || count == 0 {
			settings.AudioProfile = slices.Clone(features)
		} else {
			weight := float32(1) / float32(count+1)
			for i := range features {
				settings.AudioProfile[i] += (features[i] - settings.AudioProfile[i]) * weight
			}
		}
		settings.AudioProfileSamples = min(count+1, 100)
	}); err != nil {
		return err
	}
	if _, ok := s.catalog.Update(id, func(track *domain.Track) { track.AudioFeatures = features }); !ok {
		if track, found := s.getOnlineTrack(id); found {
			track.AudioFeatures = features
			s.updateOnlineTrack(track)
		}
	}
	return nil
}
