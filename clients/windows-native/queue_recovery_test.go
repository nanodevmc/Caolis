package main

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
)

func TestNextAfterFailure(t *testing.T) {
	s := player.State{CurrentID: "b", Queue: []domain.Track{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	failed := map[string]bool{"b": true}
	if next, ok := nextAfterFailure(s, failed); !ok || next.ID != "c" {
		t.Fatal("expected next track")
	}
	failed["c"] = true
	if _, ok := nextAfterFailure(s, failed); ok {
		t.Fatal("should stop at queue end")
	}
	s.Repeat = true
	if next, ok := nextAfterFailure(s, failed); !ok || next.ID != "a" {
		t.Fatal("expected repeat to wrap")
	}
	failed["a"] = true
	if _, ok := nextAfterFailure(s, failed); ok {
		t.Fatal("all tracks failed")
	}
}
