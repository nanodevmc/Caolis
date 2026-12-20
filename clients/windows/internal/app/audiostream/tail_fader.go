package audiostream

import (
	"io"

	"github.com/gopxl/beep/v2"
)

// tailFader delays decoded frames in a bounded ring. The final frames can
// then be faded using the actual end of the stream, even without a duration.
type tailFader struct {
	source  beep.Streamer
	ring    [][2]float64
	scratch [2048][2]float64
	head    int
	count   int
	denom   int
	ended   bool
	err     error
}

func NewTailFader(source beep.Streamer, frames int) *tailFader {
	return &tailFader{source: source, ring: make([][2]float64, max(1, frames))}
}

func (f *tailFader) end() {
	f.ended = true
	f.denom = max(1, f.count-1)
}

func (f *tailFader) Stream(dst [][2]float64) (written int, ok bool) {
	for written < len(dst) {
		if f.ended {
			if f.count == 0 {
				break
			}
			gain := float64(f.count-1) / float64(f.denom)
			for channel := range dst[written] {
				dst[written][channel] = f.ring[f.head][channel] * gain
			}
			f.head = (f.head + 1) % len(f.ring)
			f.count--
			written++
			continue
		}

		// Fill the tail first, then replace old frames with new ones.
		limit := min(len(f.scratch), len(dst)-written)
		if f.count < len(f.ring) {
			limit = min(len(f.scratch), len(f.ring)-f.count)
		}
		n, more := f.source.Stream(f.scratch[:limit])
		for _, frame := range f.scratch[:n] {
			if f.count < len(f.ring) {
				f.ring[(f.head+f.count)%len(f.ring)] = frame
				f.count++
			} else {
				dst[written] = f.ring[f.head]
				f.ring[f.head] = frame
				f.head = (f.head + 1) % len(f.ring)
				written++
			}
		}
		if n == 0 && more {
			f.err = io.ErrNoProgress
		}
		if !more || n == 0 {
			f.end()
		}
	}
	return written, written > 0
}

func (f *tailFader) Err() error {
	if f.err != nil {
		return f.err
	}
	return f.source.Err()
}
