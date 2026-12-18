package player

import (
	"errors"
	"math"
	"math/rand/v2"
	"sync"

	"github.com/nanodevmc/caolis/internal/domain"
)

var ErrEmptyQueue = errors.New("playback queue is empty")
var ErrQueueActive = errors.New("playback queue is already active")

type State struct {
	Queue        []domain.Track `json:"queue"`
	CurrentID    string         `json:"currentId"`
	CurrentIndex int            `json:"currentIndex,omitempty"`
	IsPlaying    bool           `json:"isPlaying"`
	Repeat       bool           `json:"repeat"`
	Shuffle      bool           `json:"shuffle"`
	Volume       float64        `json:"volume"`
	Position     float64        `json:"positionSeconds"`
}

// Status describes playback without copying the queue.
type Status struct {
	CurrentID    string
	CurrentIndex int
	IsPlaying    bool
	Repeat       bool
	Shuffle      bool
	Volume       float64
	Position     float64
}

type Queue struct {
	mu    sync.RWMutex
	state State
}

func NewQueue() *Queue {
	return &Queue{state: State{Volume: 0.75}}
}

func (q *Queue) Snapshot() State {
	q.mu.RLock()
	defer q.mu.RUnlock()
	snapshot := q.state
	snapshot.Queue = append([]domain.Track(nil), q.state.Queue...)
	return snapshot
}

func (q *Queue) Status() Status {
	q.mu.RLock()
	defer q.mu.RUnlock()
	s := q.state
	return Status{CurrentID: s.CurrentID, CurrentIndex: s.CurrentIndex, IsPlaying: s.IsPlaying,
		Repeat: s.Repeat, Shuffle: s.Shuffle, Volume: s.Volume, Position: s.Position}
}

func (q *Queue) Replace(tracks []domain.Track, currentID string) error {
	if len(tracks) == 0 {
		return ErrEmptyQueue
	}
	index := 0
	for i, track := range tracks {
		if track.ID == currentID {
			index = i
			break
		}
	}
	currentID = tracks[index].ID
	q.mu.Lock()
	q.state.Queue = append([]domain.Track(nil), tracks...)
	q.state.CurrentID = currentID
	q.state.CurrentIndex = index
	q.state.IsPlaying = true
	q.state.Position = 0
	q.mu.Unlock()
	return nil
}

// Restore installs a saved queue paused, so reopening never starts audio unexpectedly.
func (q *Queue) Restore(state State) error {
	if len(state.Queue) == 0 {
		return ErrEmptyQueue
	}
	if state.CurrentIndex < 0 || state.CurrentIndex >= len(state.Queue) || state.Queue[state.CurrentIndex].ID != state.CurrentID {
		state.CurrentIndex = -1
		for i, track := range state.Queue {
			if track.ID == state.CurrentID {
				state.CurrentIndex = i
				break
			}
		}
		if state.CurrentIndex < 0 {
			state.CurrentIndex, state.CurrentID, state.Position = 0, state.Queue[0].ID, 0
		}
	}
	if duration := state.Queue[state.CurrentIndex].DurationSeconds; duration > 0 && state.Position >= float64(duration) {
		state.Position = 0
	}
	if math.IsNaN(state.Position) || math.IsInf(state.Position, 0) || state.Position < 0 {
		state.Position = 0
	}
	state.IsPlaying = false
	q.mu.Lock()
	if q.state.CurrentID != "" {
		q.mu.Unlock()
		return ErrQueueActive
	}
	state.Volume = q.state.Volume
	state.Queue = append([]domain.Track(nil), state.Queue...)
	q.state = state
	q.mu.Unlock()
	return nil
}

func (q *Queue) SetPosition(id string, seconds float64) bool {
	if id == "" || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 {
		return false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.state.CurrentID != id {
		return false
	}
	q.state.Position = seconds
	return true
}

func (q *Queue) PositionFor(id string) (float64, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.state.Position, id != "" && q.state.CurrentID == id
}

func (q *Queue) Add(tracks ...domain.Track) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.state.Queue = append(q.state.Queue, tracks...)
	if q.state.CurrentID == "" && len(q.state.Queue) > 0 {
		q.state.CurrentID = q.state.Queue[0].ID
		q.state.CurrentIndex = 0
	}
}

// Remove deletes a track from the queue and reports whether the current item changed.
func (q *Queue) Remove(id string) (domain.Track, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	current := q.state.CurrentID
	currentIndex := q.currentIndexLocked()
	kept := make([]domain.Track, 0, len(q.state.Queue))
	beforeCurrent := 0
	for i, track := range q.state.Queue {
		if track.ID == id {
			continue
		}
		if i < currentIndex {
			beforeCurrent++
		}
		kept = append(kept, track)
	}
	q.state.Queue = kept
	if current != id {
		q.state.CurrentIndex = beforeCurrent
		return domain.Track{}, false
	}
	q.state.Position = 0
	if len(kept) == 0 {
		q.state.CurrentID, q.state.CurrentIndex, q.state.IsPlaying = "", 0, false
		return domain.Track{}, true
	}
	// Continue with the item after the removed one, wrapping at the end.
	if beforeCurrent >= len(kept) {
		beforeCurrent = 0
	}
	q.state.CurrentIndex = beforeCurrent
	q.state.CurrentID = kept[beforeCurrent].ID
	return kept[beforeCurrent], true
}

func (q *Queue) TogglePlayback() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.state.Queue) == 0 {
		return false
	}
	q.state.IsPlaying = !q.state.IsPlaying
	return q.state.IsPlaying
}

func (q *Queue) Next() (domain.Track, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.state.Queue) == 0 {
		return domain.Track{}, ErrEmptyQueue
	}
	index := q.currentIndexLocked()
	if q.state.Shuffle && len(q.state.Queue) > 1 {
		choices := make([]int, 0, len(q.state.Queue)-1)
		for i := range q.state.Queue {
			if i != index {
				choices = append(choices, i)
			}
		}
		index = choices[rand.IntN(len(choices))]
	} else if index+1 < len(q.state.Queue) {
		index++
	} else if q.state.Repeat {
		index = 0
	} else {
		q.state.IsPlaying = false
		return q.state.Queue[index], nil
	}
	q.state.CurrentID = q.state.Queue[index].ID
	q.state.CurrentIndex = index
	q.state.Position = 0
	q.state.IsPlaying = true
	return q.state.Queue[index], nil
}

func (q *Queue) Previous() (domain.Track, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.state.Queue) == 0 {
		return domain.Track{}, ErrEmptyQueue
	}
	index := q.currentIndexLocked()
	if index > 0 {
		index--
	} else if q.state.Repeat {
		index = len(q.state.Queue) - 1
	}
	q.state.CurrentID = q.state.Queue[index].ID
	q.state.CurrentIndex = index
	q.state.Position = 0
	q.state.IsPlaying = true
	return q.state.Queue[index], nil
}

func (q *Queue) SetOptions(repeat, shuffle bool) {
	q.mu.Lock()
	q.state.Repeat = repeat
	q.state.Shuffle = shuffle
	q.mu.Unlock()
}

func (q *Queue) SetVolume(volume float64) error {
	if math.IsNaN(volume) || math.IsInf(volume, 0) || volume < 0 || volume > 1 {
		return errors.New("volume must be between 0 and 1")
	}
	q.mu.Lock()
	q.state.Volume = volume
	q.mu.Unlock()
	return nil
}

func (q *Queue) currentIndexLocked() int {
	if i := q.state.CurrentIndex; i >= 0 && i < len(q.state.Queue) && q.state.Queue[i].ID == q.state.CurrentID {
		return i
	}
	for i, track := range q.state.Queue {
		if track.ID == q.state.CurrentID {
			return i
		}
	}
	return 0
}
