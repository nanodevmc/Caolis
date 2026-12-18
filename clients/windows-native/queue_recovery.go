package main

import (
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
)

// resolveSessionQueue preserves the selected occurrence when missing files are
// removed. If that occurrence vanished, resume at the next surviving item.
func resolveSessionQueue(state player.State, lookup func(string) (domain.Track, bool)) player.State {
	current := state.CurrentIndex
	if current < 0 || current >= len(state.Queue) || state.Queue[current].ID != state.CurrentID {
		current = -1
		for i, track := range state.Queue {
			if track.ID == state.CurrentID {
				current = i
				break
			}
		}
	}
	resolved := make([]domain.Track, 0, len(state.Queue))
	selected, next := -1, -1
	for i, track := range state.Queue {
		actual, ok := lookup(track.ID)
		if !ok && track.StreamURL != "" {
			actual, ok = track, true
		}
		if !ok {
			continue
		}
		if i == current {
			selected = len(resolved)
		} else if i > current && next < 0 {
			next = len(resolved)
		}
		resolved = append(resolved, actual)
	}
	state.Queue = resolved
	if len(resolved) == 0 {
		state.CurrentID, state.CurrentIndex, state.Position, state.IsPlaying = "", 0, 0, false
		return state
	}
	if selected < 0 {
		selected = next
		if selected < 0 {
			selected = 0
		}
		state.Position = 0
	}
	state.CurrentIndex, state.CurrentID = selected, resolved[selected].ID
	return state
}

// Skip unavailable sources without looping forever when a queue is exhausted.
func nextAfterFailure(state player.State, failed map[string]bool) (domain.Track, bool) {
	start := state.CurrentIndex
	if start < 0 || start >= len(state.Queue) || state.Queue[start].ID != state.CurrentID {
		start = -1
		for i, t := range state.Queue {
			if t.ID == state.CurrentID {
				start = i
				break
			}
		}
	}
	for i := start + 1; i < len(state.Queue); i++ {
		if !failed[state.Queue[i].ID] {
			return state.Queue[i], true
		}
	}
	if state.Repeat || state.Shuffle {
		for i := 0; i <= start; i++ {
			if !failed[state.Queue[i].ID] {
				return state.Queue[i], true
			}
		}
	}
	return domain.Track{}, false
}
