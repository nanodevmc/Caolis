package audiofeatures

import (
	"math"
	"testing"
)

func TestExtractBuildsNormalizedLogFrequencyFeatures(t *testing.T) {
	const rate = 48_000
	samples := make([]float32, rate/2)
	for i := range samples {
		samples[i] = float32(math.Sin(2 * math.Pi * 440 * float64(i) / rate))
	}
	features := Extract(samples, rate)
	if len(features) != FeatureCount {
		t.Fatalf("got %d features, want %d", len(features), FeatureCount)
	}
	peak := float32(0)
	for _, value := range features {
		peak = max(peak, value)
	}
	if math.Abs(float64(peak-1)) > 0.0001 {
		t.Fatalf("feature peak = %v, want 1", peak)
	}
}

func TestDifferentTonesProduceDifferentProfiles(t *testing.T) {
	makeTone := func(frequency float64) []float32 {
		values := make([]float32, 12_000)
		for i := range values {
			values[i] = float32(math.Sin(2 * math.Pi * frequency * float64(i) / 48_000))
		}
		return values
	}
	low, high := Extract(makeTone(220), 48_000), Extract(makeTone(8_000), 48_000)
	if len(low) != FeatureCount || len(high) != FeatureCount {
		t.Fatal("expected valid feature vectors")
	}
	identical := true
	for i := range low {
		identical = identical && low[i] == high[i]
	}
	if identical {
		t.Fatal("different tones produced identical features")
	}
}
