package wave

import (
	"math"
	"testing"
)

func TestWaveAmplitude(t *testing.T) {
	if Amplitude(0) >= Amplitude(.25) || Amplitude(.25) >= Amplitude(.8) || Amplitude(.8) >= Amplitude(1) {
		t.Fatal("wave must respond to level")
	}
	if Amplitude(2) > 1 || Amplitude(-1) < 0 || math.IsNaN(Amplitude(math.NaN())) {
		t.Fatal("wave bounds")
	}
}

func TestWaveDisplayLevelsPreserveDynamics(t *testing.T) {
	var levels [64]float64
	for i := range levels {
		levels[i] = 0.6
	}
	levels[0], levels[1] = 0.4, 0.8
	display := DisplayLevels(levels)
	if display[1]-display[0] <= levels[1]-levels[0] {
		t.Fatal("compressed audio dynamics were not expanded")
	}
	for _, level := range DisplayLevels([64]float64{}) {
		if level != 0 {
			t.Fatal("silence should remain silent")
		}
	}
}

func TestQuietWaveRemainsVisible(t *testing.T) {
	var quiet [64]float64
	quiet[1], quiet[2] = .006, .012
	display := DisplayLevels(quiet)
	if display[0] != 0 || display[2] <= display[1] || display[2] < .6 {
		t.Fatalf("quiet waveform lost its shape: %v", display[:3])
	}
	if Amplitude(1) > .8 {
		t.Fatal("waveform exceeds its display area")
	}
}
