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

const PrefetchTrackCount = 3

type State struct {
	Queue         []domain.Track `json:"queue"`
	CurrentID     string         `json:"currentId"`
	CurrentIndex  int            `json:"currentIndex,omitempty"`
	IsPlaying     bool           `json:"isPlaying"`
	Repeat        bool           `json:"repeat"`
	Shuffle       bool           `json:"shuffle"`
	Volume        float64        `json:"volume"`
	Position      float64        `json:"positionSeconds"`
	ShuffleOrder  []int          `json:"shuffleOrder,omitempty"`
	ShuffleCursor int            `json:"shuffleCursor,omitempty"`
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
	mu               sync.RWMutex
	state            State
	nextShuffleOrder []int
}

func NewQueue() *Queue {
	return &Queue{state: State{Volume: 0.75}}
}

func (q *Queue) Snapshot() State {
	q.mu.RLock()
	defer q.mu.RUnlock()
	snapshot := q.state
	snapshot.Queue = append([]domain.Track(nil), q.state.Queue...)
	snapshot.ShuffleOrder = append([]int(nil), q.state.ShuffleOrder...)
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
	q.resetShuffleLocked()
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
	state.ShuffleOrder = append([]int(nil), state.ShuffleOrder...)
	q.state = state
	if !q.state.Shuffle || !q.validShuffleLocked() {
		q.resetShuffleLocked()
	}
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
	oldLen := len(q.state.Queue)
	if len(tracks) > 0 {
		q.nextShuffleOrder = nil
	}
	q.state.Queue = append(q.state.Queue, tracks...)
	if q.state.CurrentID == "" && len(q.state.Queue) > 0 {
		q.state.CurrentID = q.state.Queue[0].ID
		q.state.CurrentIndex = 0
	}
	if q.state.Shuffle && len(tracks) > 0 {
		if !q.shuffleReadyPrefixLocked(oldLen) {
			q.resetShuffleLocked()
		} else {
			added := make([]int, len(tracks))
			for i := range added {
				added[i] = oldLen + i
			}
			rand.Shuffle(len(added), func(i, j int) { added[i], added[j] = added[j], added[i] })
			q.state.ShuffleOrder = append(q.state.ShuffleOrder, added...)
		}
	}
}

// UpdateWaveUpcoming refreshes recommendations without interrupting playback
// or losing the already played portion of the queue.
func (q *Queue) UpdateWaveUpcoming(tracks []domain.Track) {
	q.mu.Lock()
	defer q.mu.Unlock()
	i := q.state.CurrentIndex
	if i < 0 || i >= len(q.state.Queue) || q.state.Queue[i].ID != q.state.CurrentID {
		return
	}
	queue := append([]domain.Track(nil), q.state.Queue[:i+1]...)
	seen := make(map[string]bool, len(queue))
	for _, track := range queue {
		seen[track.ID] = true
	}
	// Retain any explicitly queued items that are absent from the new mix.
	for _, list := range [][]domain.Track{tracks, q.state.Queue[i+1:]} {
		for _, track := range list {
			if track.ID != "" && !seen[track.ID] {
				seen[track.ID] = true
				queue = append(queue, track)
			}
		}
	}
	q.state.Queue = queue
	q.nextShuffleOrder = nil
	q.resetShuffleLocked()
}

// Remove deletes a track from the queue and reports whether the current item changed.
func (q *Queue) Remove(id string) (domain.Track, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	current := q.state.CurrentID
	currentIndex := q.currentIndexLocked()
	kept := make([]domain.Track, 0, len(q.state.Queue))
	remap := make([]int, len(q.state.Queue))
	beforeCurrent := 0
	for i, track := range q.state.Queue {
		if track.ID == id {
			remap[i] = -1
			continue
		}
		remap[i] = len(kept)
		if i < currentIndex {
			beforeCurrent++
		}
		kept = append(kept, track)
	}
	if len(kept) == len(q.state.Queue) {
		return domain.Track{}, false
	}
	q.nextShuffleOrder = nil
	oldOrder, oldCursor := q.state.ShuffleOrder, q.state.ShuffleCursor
	q.state.Queue = kept
	if len(kept) == 0 {
		q.state.CurrentID, q.state.CurrentIndex, q.state.IsPlaying, q.state.Position = "", 0, false, 0
		q.resetShuffleLocked()
		return domain.Track{}, current != ""
	}
	if q.state.Shuffle {
		order := make([]int, 0, len(kept))
		cursor, next := -1, -1
		for i, oldIndex := range oldOrder {
			if oldIndex < 0 || oldIndex >= len(remap) || remap[oldIndex] < 0 {
				continue
			}
			if oldIndex == currentIndex {
				cursor = len(order)
			}
			if i > oldCursor && next < 0 {
				next = len(order)
			}
			order = append(order, remap[oldIndex])
		}
		if len(order) == len(kept) {
			q.state.ShuffleOrder = order
			if cursor < 0 {
				if next < 0 {
					next = 0
				}
				cursor = next
			}
			q.state.ShuffleCursor = cursor
			q.state.CurrentIndex = order[cursor]
			q.state.CurrentID = kept[q.state.CurrentIndex].ID
			if current == id {
				q.state.Position = 0
				return kept[q.state.CurrentIndex], true
			}
			return domain.Track{}, false
		}
		// Repair an invalid shuffle order before continuing in queue order.
		q.state.CurrentIndex = min(beforeCurrent, len(kept)-1)
		q.state.CurrentID = kept[q.state.CurrentIndex].ID
		q.resetShuffleLocked()
		if current == id {
			q.state.Position = 0
			return kept[q.state.CurrentIndex], true
		}
		return domain.Track{}, false
	}
	if current != id {
		q.state.CurrentIndex = beforeCurrent
		return domain.Track{}, false
	}
	q.state.Position = 0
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
	return q.nextLocked()
}

// Upcoming returns tracks in actual playback order without advancing the queue.
// A shuffled repeat pass is prepared once so prefetch and Next use the same order.
func (q *Queue) Upcoming(limit int) []domain.Track {
	q.mu.Lock()
	defer q.mu.Unlock()
	if limit <= 0 || len(q.state.Queue) < 2 || q.state.CurrentID == "" {
		return nil
	}
	index := q.currentIndexLocked()
	seen := map[string]bool{q.state.CurrentID: true}
	result := make([]domain.Track, 0, min(limit, len(q.state.Queue)-1))
	add := func(i int) {
		if i < 0 || i >= len(q.state.Queue) || len(result) >= limit {
			return
		}
		t := q.state.Queue[i]
		if t.ID != "" && !seen[t.ID] {
			seen[t.ID] = true
			result = append(result, t)
		}
	}
	if q.state.Shuffle && q.shuffleReadyLocked() {
		for _, i := range q.state.ShuffleOrder[q.state.ShuffleCursor+1:] {
			add(i)
		}
		if q.state.Repeat && len(result) < limit {
			if len(q.nextShuffleOrder) == 0 {
				last := q.state.ShuffleOrder[len(q.state.ShuffleOrder)-1]
				q.nextShuffleOrder = newShuffleOrder(len(q.state.Queue), last)
			}
			for _, i := range q.nextShuffleOrder {
				add(i)
			}
		}
	} else {
		for step := 1; step < len(q.state.Queue); step++ {
			i := index + step
			if i >= len(q.state.Queue) {
				if !q.state.Repeat {
					break
				}
				i %= len(q.state.Queue)
			}
			add(i)
		}
	}
	return result
}

func (q *Queue) nextLocked() (domain.Track, error) {
	if len(q.state.Queue) == 0 {
		return domain.Track{}, ErrEmptyQueue
	}
	index := q.currentIndexLocked()
	if q.state.Shuffle {
		if !q.shuffleReadyLocked() {
			q.resetShuffleLocked()
		}
		if q.state.ShuffleCursor+1 < len(q.state.ShuffleOrder) {
			q.state.ShuffleCursor++
		} else if q.state.Repeat {
			q.nextShufflePassLocked(index)
		} else {
			q.state.IsPlaying = false
			return q.state.Queue[index], nil
		}
		index = q.state.ShuffleOrder[q.state.ShuffleCursor]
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

// SkipFailed advances in playback order without rebuilding the shuffle pass.
// If no playable item remains, leave the original queue state untouched.
func (q *Queue) SkipFailed(failed map[string]bool) (domain.Track, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	previous := q.state
	limit := len(q.state.Queue)
	if q.state.Repeat && q.state.Shuffle {
		// A new shuffled pass may place the only available item at its end.
		limit += len(q.state.Queue)
	}
	for i := 0; i < limit; i++ {
		t, err := q.nextLocked()
		if err != nil || !q.state.IsPlaying {
			break
		}
		if !failed[t.ID] {
			return t, true
		}
	}
	q.state = previous
	return domain.Track{}, false
}

// Every pass includes every occurrence once. Avoid an immediate repeat across
// the boundary while keeping the previous last item in the new permutation.
func (q *Queue) nextShufflePassLocked(previous int) {
	order := q.nextShuffleOrder
	q.nextShuffleOrder = nil
	if len(order) != len(q.state.Queue) {
		order = newShuffleOrder(len(q.state.Queue), previous)
	}
	q.state.ShuffleOrder, q.state.ShuffleCursor = order, 0
}

func newShuffleOrder(count, previous int) []int {
	order := make([]int, count)
	for i := range order {
		order[i] = i
	}
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	if len(order) > 1 && order[0] == previous {
		i := 1 + rand.IntN(len(order)-1)
		order[0], order[i] = order[i], order[0]
	}
	return order
}

func (q *Queue) Previous() (domain.Track, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.state.Queue) == 0 {
		return domain.Track{}, ErrEmptyQueue
	}
	index := q.currentIndexLocked()
	if q.state.Shuffle {
		if !q.shuffleReadyLocked() {
			q.resetShuffleLocked()
		}
		if q.state.ShuffleCursor > 0 {
			q.state.ShuffleCursor--
		} else if q.state.Repeat {
			q.state.ShuffleCursor = len(q.state.ShuffleOrder) - 1
		}
		index = q.state.ShuffleOrder[q.state.ShuffleCursor]
	} else if index > 0 {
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
	if q.state.Repeat != repeat || q.state.Shuffle != shuffle {
		q.nextShuffleOrder = nil
	}
	q.state.Repeat = repeat
	changed := q.state.Shuffle != shuffle
	q.state.Shuffle = shuffle
	if changed {
		q.resetShuffleLocked()
	}
	q.mu.Unlock()
}

func (q *Queue) resetShuffleLocked() {
	q.nextShuffleOrder = nil
	q.state.ShuffleOrder, q.state.ShuffleCursor = nil, 0
	if !q.state.Shuffle || len(q.state.Queue) == 0 {
		return
	}
	current := q.currentIndexLocked()
	order := make([]int, 0, len(q.state.Queue))
	order = append(order, current)
	for i := range q.state.Queue {
		if i != current {
			order = append(order, i)
		}
	}
	rand.Shuffle(len(order)-1, func(i, j int) { order[i+1], order[j+1] = order[j+1], order[i+1] })
	q.state.ShuffleOrder = order
}

func (q *Queue) shuffleReadyLocked() bool {
	return q.shuffleReadyPrefixLocked(len(q.state.Queue))
}

func (q *Queue) shuffleReadyPrefixLocked(length int) bool {
	return length > 0 && len(q.state.ShuffleOrder) == length && q.state.ShuffleCursor >= 0 &&
		q.state.ShuffleCursor < len(q.state.ShuffleOrder) && q.state.ShuffleOrder[q.state.ShuffleCursor] == q.currentIndexLocked()
}

// Validate persisted permutations before using them as queue indices.
func (q *Queue) validShuffleLocked() bool {
	return q.validShufflePrefixLocked(len(q.state.Queue))
}

func (q *Queue) validShufflePrefixLocked(length int) bool {
	order := q.state.ShuffleOrder
	if !q.shuffleReadyPrefixLocked(length) {
		return false
	}
	seen := make([]bool, length)
	for _, index := range order {
		if index < 0 || index >= length || seen[index] {
			return false
		}
		seen[index] = true
	}
	return true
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
