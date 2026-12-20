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
