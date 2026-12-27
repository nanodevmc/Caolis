// Package audiofeatures extracts a compact log-frequency spectrum for local
// recommendations. Platform decoders supply mono PCM; this package owns the
// shared feature transform used by every client.
package audiofeatures

import (
	"math"
	"math/cmplx"
)

const (
	FeatureCount = 128
	fftSize      = 2048
	hopSize      = 1024
)

// Valid reports whether values are a normalized profile in the shared format.
func Valid(values []float32) bool {
	if len(values) != FeatureCount {
		return false
	}
	for _, value := range values {
		if math.IsNaN(float64(value)) || value < 0 || value > 1 {
			return false
		}
	}
	return true
}

func Extract(samples []float32, sampleRate int) []float32 {
	if len(samples) < fftSize || sampleRate <= 0 {
		return nil
	}
	for _, sample := range samples {
		if math.IsNaN(float64(sample)) || math.IsInf(float64(sample), 0) {
			return nil
		}
	}
	low, high := 28.0, math.Min(18_000, float64(sampleRate)/2)
	if high <= low {
		return nil
	}
	accumulated := make([]float64, FeatureCount)
	counts := make([]int, FeatureCount)
	window := make([]float64, fftSize)
	frame := make([]complex128, fftSize)
	// Frequency bins map to the same bands in every frame.
	var bandForBin [fftSize / 2]int
	for i := range bandForBin {
		bandForBin[i] = -1
	}
	logRange := math.Log(high / low)
	for bin := 1; bin < fftSize/2; bin++ {
		frequency := float64(bin*sampleRate) / fftSize
		if frequency < low || frequency > high {
			continue
		}
		bandForBin[bin] = min(FeatureCount-1, int(math.Log(frequency/low)/logRange*FeatureCount))
	}
	for i := range window {
		window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(fftSize-1))
	}
	frameCount := 0
	for start := 0; start+fftSize <= len(samples); start += hopSize {
		for i := range frame {
			frame[i] = complex(float64(samples[start+i])*window[i], 0)
		}
		fft(frame)
		for bin := 1; bin < fftSize/2; bin++ {
			band := bandForBin[bin]
			if band < 0 {
				continue
			}
			real, imaginary := real(frame[bin]), imag(frame[bin])
			accumulated[band] += real*real + imaginary*imaginary
			counts[band]++
		}
		frameCount++
	}
	if frameCount == 0 {
		return nil
	}
	logarithmic := make([]float64, FeatureCount)
	peak := 0.0
	for i := range logarithmic {
		if counts[i] != 0 {
			logarithmic[i] = math.Log1p(accumulated[i] / float64(counts[i]) / float64(frameCount))
		}
		peak = math.Max(peak, logarithmic[i])
	}
	if peak == 0 {
		return nil
	}
	features := make([]float32, FeatureCount)
	for i, value := range logarithmic {
		features[i] = float32(math.Max(0, math.Min(1, value/peak)))
	}
	return features
}

func fft(values []complex128) {
	n := len(values)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			values[i], values[j] = values[j], values[i]
		}
	}
	for length := 2; length <= n; length <<= 1 {
		angle := -2 * math.Pi / float64(length)
		root := cmplx.Rect(1, angle)
		for offset := 0; offset < n; offset += length {
			factor := complex(1.0, 0)
			for index := 0; index < length/2; index++ {
				even, odd := offset+index, offset+index+length/2
				oddValue := values[odd] * factor
				values[odd] = values[even] - oddValue
				values[even] += oddValue
				factor *= root
			}
		}
	}
}
