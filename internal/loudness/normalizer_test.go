package loudness

import (
	"math"
	"testing"
)

func TestNormalizerAdjustsAndLimits(t *testing.T) {
	for _, tc := range []struct{ level, min, max float64 }{{0.02, 1.9, 2.01}, {0.8, 0.25, 0.3}, {0, 0.99, 1.01}} {
		n := New(1000)
		var gain float64
		for i := 0; i < 10000; i++ {
			gain = n.Gain(tc.level, -tc.level)
		}
		if gain < tc.min || gain > tc.max || math.IsNaN(gain) {
			t.Fatalf("level %v: gain %v", tc.level, gain)
		}
		if peakGain := n.Gain(1, -1); peakGain > 0.98 {
			t.Fatalf("unlimited peak: %v", peakGain)
		}
	}
}

func TestNormalizerSmoothsChanges(t *testing.T) {
	n := New(1000)
	for i := 0; i < 400; i++ {
		n.Gain(0.01, 0.01)
	}
	if gain := n.Gain(0.01, 0.01); gain < 1 || gain > 1.02 {
		t.Fatalf("abrupt gain: %v", gain)
	}
}
