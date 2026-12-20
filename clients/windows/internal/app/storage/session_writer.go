package storage

import (
	"log"
	"sync"

	"github.com/nanodevmc/caolis/internal/player"
)

type sessionPersistence interface {
	Save(player.Session) error
	SavePosition(string, float64) error
}

type sessionWrite struct {
	session  *player.Session
	id       string
	position float64
}

// SessionWriter serializes disk writes away from the UI. Pending snapshots are
// replaced by newer ones, and shutdown waits for the final write.
type SessionWriter struct {
	store   sessionPersistence
	mu      sync.Mutex
	pending *sessionWrite
	wake    chan struct{}
	done    chan struct{}
	started bool
	closed  bool
}

func NewSessionWriter(store sessionPersistence) *SessionWriter {
	return &SessionWriter{store: store, wake: make(chan struct{}, 1), done: make(chan struct{})}
}

func (w *SessionWriter) signalLocked() {
	if !w.started {
		w.started = true
		go w.run()
	}
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// save takes ownership of the queue snapshot. The caller must not modify it.
func (w *SessionWriter) Save(s player.Session) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.pending = &sessionWrite{session: &s}
	w.signalLocked()
}

func (w *SessionWriter) Position(id string, seconds float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	if w.pending != nil && w.pending.session != nil {
		if w.pending.session.State.CurrentID == id {
			w.pending.session.State.Position = seconds
		}
	} else {
		w.pending = &sessionWrite{id: id, position: seconds}
	}
	w.signalLocked()
}

func (w *SessionWriter) run() {
	defer close(w.done)
	for range w.wake {
		for {
			w.mu.Lock()
			op, closed := w.pending, w.closed
			w.pending = nil
			w.mu.Unlock()
			if op == nil {
				if closed {
					return
				}
				break
			}
			var err error
			if op.session != nil {
				err = w.store.Save(*op.session)
			} else {
				err = w.store.SavePosition(op.id, op.position)
			}
			if err != nil {
				log.Printf("save playback session: %v", err)
			}
		}
	}
}

func (w *SessionWriter) Close() {
	w.mu.Lock()
	if !w.closed {
		w.closed = true
		if !w.started {
			close(w.done)
		} else {
			w.signalLocked()
		}
	}
	w.mu.Unlock()
	<-w.done
}
