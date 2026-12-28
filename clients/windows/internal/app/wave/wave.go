package wave

import (
	"math"
	"time"
)

func Amplitude(level float64) float64 {
	if math.IsNaN(level) || math.IsInf(level, 0) {
		return 0.1
	}
	return 0.08 + 0.70*math.Pow(max(0, min(1, level)), 0.9)
}

var waveAmplitudeTable = func() [257]float64 {
	var table [257]float64
	for i := range table {
		table[i] = Amplitude(float64(i) / 256)
	}
	return table
}()

func FastAmplitude(level float64) float64 {
	if math.IsNaN(level) || math.IsInf(level, 0) {
		return waveAmplitudeTable[0]
	}
	x := max(0.0, min(1.0, level)) * 256
	i := min(255, int(x))
	return waveAmplitudeTable[i] + (waveAmplitudeTable[i+1]-waveAmplitudeTable[i])*(x-float64(i))
}

func Smooth(previous, target [64]float64, elapsed time.Duration) [64]float64 {
	alpha := 1 - math.Exp(-max(0.0, min(100.0, float64(elapsed)/float64(time.Millisecond)))/22)
	for i := range previous {
		previous[i] += (target[i] - previous[i]) * alpha
	}
	return previous
}

// Scale the recent peak history independently of the output volume. A small
// floor keeps silence and noise from becoming a full-height waveform.
func DisplayLevels(levels [64]float64) [64]float64 {
	peak := 0.0
	for i, level := range levels {
		if math.IsNaN(level) || math.IsInf(level, 0) {
			level = 0
		}
		levels[i] = max(0, min(1, level))
		peak = max(peak, levels[i])
	}
	const floor = 0.015
	reference := max(floor, peak)
	for i, level := range levels {
		levels[i] = 0.95 * math.Pow(level/reference, 0.85)
	}
	return levels
}
