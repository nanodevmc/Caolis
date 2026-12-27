package listening

import (
	"math"
	"time"
)

// EarlySkipWeight falls from full strength at five seconds to zero at fifteen.
// Near-complete listens of short tracks do not count as early skips.
func EarlySkipWeight(seconds, duration float64) float64 {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 {
		return 0
	}
	if duration > 0 && seconds >= duration*0.8 {
		return 0
	}
	return math.Min(1, math.Max(0, (15-seconds)/10))
}

// Session measures active playback time, excluding pauses and loading.
type Session struct {
	id              string
	elapsed         time.Duration
	since           time.Time
	playing, marked bool
}

func (s *Session) Start(id string, playing bool, now time.Time) {
	if s.id != id {
		*s = Session{id: id}
	}
	s.SetPlaying(playing, now)
}

func (s *Session) SetPlaying(playing bool, now time.Time) {
	if s.id == "" || s.playing == playing {
		return
	}
	if s.playing && now.After(s.since) {
		s.elapsed += now.Sub(s.since)
	}
	s.playing = playing
	if playing {
		s.since = now
	}
}

// TakeSkip records at most one skip per playback session.
func (s *Session) TakeSkip(id string, duration float64, now time.Time) float64 {
	if id == "" || s.id != id || !s.playing || s.marked {
		return 0
	}
	elapsed := s.elapsed
	if now.After(s.since) {
		elapsed += now.Sub(s.since)
	}
	weight := EarlySkipWeight(elapsed.Seconds(), duration)
	if weight > 0 {
		s.marked = true
	}
	return weight
}

func (s *Session) Reset() { *s = Session{} }
