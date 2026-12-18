// Package loudness provides a bounded, streaming RMS gain adjustment.
package loudness

import "math"

// Normalizer measures unattenuated stereo PCM in 400 ms windows. Gain changes
// gradually and is bounded to avoid amplifying quiet noise without limit.
type Normalizer struct {
	window, frames                   int
	energy, gain, target, rise, fall float64
}

func New(rate int) *Normalizer {
	if rate < 1 {
		rate = 44100
	}
	return &Normalizer{window: max(1, rate*2/5), gain: 1, target: 1,
		rise: 1 - math.Exp(-1/(float64(rate)*1.0)), fall: 1 - math.Exp(-1/(float64(rate)*0.2))}
}

// Gain consumes one stereo frame and returns a gain with peak headroom.
func (n *Normalizer) Gain(left, right float64) float64 {
	peak := max(math.Abs(left), math.Abs(right))
	n.energy += (left*left + right*right) * 0.5
	n.frames++
	if n.frames >= n.window {
		rms := math.Sqrt(n.energy / float64(n.frames))
		if rms > 0.003 {
			n.target = max(0.25, min(2, 0.1259/rms))
		} else {
			n.target = 1
		}
		n.energy, n.frames = 0, 0
	}
	rate := n.rise
	if n.target < n.gain {
		rate = n.fall
	}
	n.gain += (n.target - n.gain) * rate
	if peak > 0 {
		return min(n.gain, 0.98/peak)
	}
	return n.gain
}
