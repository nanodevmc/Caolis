package main

import (
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

// Group fast provider pages so they cannot flood the UI message queue.
type trackBatch struct {
	mu      sync.Mutex
	tracks  []domain.Track
	timer   *time.Timer
	closed  bool
	post    func(func())
	consume func([]domain.Track)
}

func newTrackBatch(post func(func()), consume func([]domain.Track)) *trackBatch {
	return &trackBatch{post: post, consume: consume}
}

func (b *trackBatch) add(tracks []domain.Track) {
	if len(tracks) == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.tracks = append(b.tracks, tracks...)
	if b.timer == nil {
		b.timer = time.AfterFunc(100*time.Millisecond, b.flush)
	}
}

func (b *trackBatch) flushLocked() {
	if b.timer != nil {
		b.timer.Stop()
		b.timer = nil
	}
	if len(b.tracks) > 0 {
		tracks := b.tracks
		b.tracks = nil
		// Queue the callback while holding the lock to preserve ordering with
		// finish, which posts the final source status after this batch.
		b.post(func() { b.consume(tracks) })
	}
}

func (b *trackBatch) flush() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.closed {
		b.flushLocked()
	}
}

func (b *trackBatch) finish(publish bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	if publish {
		b.flushLocked()
	} else {
		if b.timer != nil {
			b.timer.Stop()
		}
		b.tracks = nil
	}
	b.closed = true
}
