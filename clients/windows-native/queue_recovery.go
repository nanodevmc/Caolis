package main

import (
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
)

// Skip unavailable sources without looping forever when a queue is exhausted.
func nextAfterFailure(state player.State, failed map[string]bool) (domain.Track, bool) {
	start := -1
	for i, t := range state.Queue {
		if t.ID == state.CurrentID {
			start = i
			break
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
