package wave

import (
	"math"
	"time"
)

func Amplitude(level float64) float64 {
	if math.IsNaN(level) || math.IsInf(level, 0) {
		return 0.1
	}
	return 0.1 + 0.88*math.Pow(max(0, min(1, level)), 0.75)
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
	alpha := 1 - math.Exp(-max(0.0, min(100.0, float64(elapsed)/float64(time.Millisecond)))/45)
	for i := range previous {
		previous[i] += (target[i] - previous[i]) * alpha
	}
	return previous
}

// Expand the range of recent peaks so compressed music still shows its dynamics.
func DisplayLevels(levels [64]float64) [64]float64 {
	low, high := 1.0, 0.0
	for i, level := range levels {
		if math.IsNaN(level) || math.IsInf(level, 0) {
			level = 0
		}
		level = max(0, min(1, level))
		levels[i] = level
		low, high = min(low, level), max(high, level)
	}
	if high-low < 0.03 {
		return levels
	}
	for i, level := range levels {
		levels[i] = 0.25*level + 0.75*(level-low)/(high-low)*min(1, high*2)
	}
	return levels
}
