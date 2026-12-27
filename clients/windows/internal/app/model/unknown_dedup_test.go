package model

import (
	"context"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
)

func TestUnknownMixDeduplicatesAcrossProviders(t *testing.T) {
	tracks := []domain.Track{
		{ID: "one", Title: "Song", Artist: "Artist", StreamURL: "one"},
		{ID: "two", Title: " song ", Artist: "artist", StreamURL: "two"},
		{ID: "three", Title: "Song", Artist: "Other", StreamURL: "three"},
		{ID: "four", Title: "Another", Artist: "Artist", StreamURL: "four"},
	}
	mix := unknownMix(tracks, func(string) bool { return false })
	if len(mix) != 3 {
		t.Fatalf("got %d tracks, want 3 distinct songs", len(mix))
	}
}

func TestPlaybackActionsCancelUnknownDiscovery(t *testing.T) {
	for _, action := range []string{"toggle", "next", "previous", "shutdown"} {
		t.Run(action, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			m := &Model{Queue: player.NewQueue(), unknownCancel: cancel, Notice: "loading"}
			switch action {
			case "toggle":
				m.Loading = true
				m.Toggle()
			case "next":
				m.Step(false)
			case "previous":
				m.Step(true)
			case "shutdown":
				m.Closing = true
				m.CancelUnknown()
			}
			if ctx.Err() == nil || m.unknownCancel != nil || m.Notice != "" {
				t.Fatal("pending discovery was not canceled")
			}
		})
	}
}
