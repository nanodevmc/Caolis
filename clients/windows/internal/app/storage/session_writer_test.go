package storage

import (
	"sync"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/player"
)

type blockedSessionStore struct {
	started, release chan struct{}
	once             sync.Once
	writes           []sessionWrite
}

func (s *blockedSessionStore) Save(session player.Session) error {
	s.once.Do(func() { close(s.started); <-s.release })
	s.writes = append(s.writes, sessionWrite{session: &session})
	return nil
}

func (s *blockedSessionStore) SavePosition(id string, position float64) error {
	s.writes = append(s.writes, sessionWrite{id: id, position: position})
	return nil
}

func TestSessionWriterCoalescesAndFlushes(t *testing.T) {
	store := &blockedSessionStore{started: make(chan struct{}), release: make(chan struct{})}
	w := NewSessionWriter(store)
	w.Save(player.Session{State: player.State{CurrentID: "a"}})
	select {
	case <-store.started:
	case <-time.After(3 * time.Second):
		t.Fatal("writer did not start")
	}
	// These calls must remain responsive while the first disk write is blocked.
	for i := 0; i < 100; i++ {
		w.Save(player.Session{State: player.State{CurrentID: "b"}})
	}
	w.Save(player.Session{State: player.State{CurrentID: "c"}})
	w.Position("b", 99) // stale position must not overwrite the new session
	w.Position("c", 42)
	close(store.release)
	w.Close()
	if len(store.writes) != 2 || store.writes[0].session.State.CurrentID != "a" ||
		store.writes[1].session.State.CurrentID != "c" || store.writes[1].session.State.Position != 42 {
		t.Fatalf("unexpected writes: %+v", store.writes)
	}
	w.Save(player.Session{}) // closed writers ignore later requests
	w.Close()
}

func TestSessionWriterOrdersPositionAfterSession(t *testing.T) {
	store := &blockedSessionStore{started: make(chan struct{}), release: make(chan struct{})}
	w := NewSessionWriter(store)
	w.Save(player.Session{State: player.State{CurrentID: "a"}})
	select {
	case <-store.started:
	case <-time.After(3 * time.Second):
		t.Fatal("writer did not start")
	}
	w.Position("a", 12)
	w.Position("a", 18)
	close(store.release)
	w.Close()
	if len(store.writes) != 2 || store.writes[0].session == nil || store.writes[1].session != nil ||
		store.writes[1].id != "a" || store.writes[1].position != 18 {
		t.Fatalf("unexpected writes: %+v", store.writes)
	}
}
