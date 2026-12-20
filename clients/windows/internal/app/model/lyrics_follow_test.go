package model

import (
	"context"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/internal/player"
)

type pendingLyrics struct {
	ctx    context.Context
	query  lyrics.Query
	result chan *lyrics.Record
}

type controlledLyrics chan pendingLyrics

func (p controlledLyrics) Lookup(ctx context.Context, q lyrics.Query) (*lyrics.Record, error) {
	r := pendingLyrics{ctx: ctx, query: q, result: make(chan *lyrics.Record, 1)}
	p <- r
	// Simulate a provider that completes after cancellation.
	return <-r.result, nil
}

func TestLyricsFollowTrackAndRejectLateResults(t *testing.T) {
	requests := make(controlledLyrics, 2)
	posts := make(chan func(), 2)
	m := &Model{Page: "lyrics", LyricFollow: true, PageScroll: make(map[string]int), Queue: player.NewQueue(),
		lyricProvider: requests, Post: func(f func()) { posts <- f }, Changed: func() {}}
	receive := func() pendingLyrics {
		t.Helper()
		select {
		case r := <-requests:
			return r
		case <-time.After(5 * time.Second):
			t.Fatal("lyrics request timed out")
			return pendingLyrics{}
		}
	}
	apply := func() {
		t.Helper()
		select {
		case f := <-posts:
			f()
		case <-time.After(5 * time.Second):
			t.Fatal("lyrics result timed out")
		}
	}
	a := domain.Track{ID: "a", Title: "First"}
	b := domain.Track{ID: "b", Title: "Second"}
	m.requestLyrics(a)
	first := receive()
	m.Scroll = 50
	m.followLyricsFor(b, true)
	second := receive()
	if first.ctx.Err() == nil || second.query.Title != "Second" || m.Scroll != 0 || !m.LyricLoading || m.Lyric != nil {
		t.Fatal("track change did not reset lyrics and cancel the old request")
	}
	second.result <- &lyrics.Record{PlainLyrics: "new text"}
	apply()
	first.result <- &lyrics.Record{PlainLyrics: "old text"}
	apply()
	if m.LyricTrack.ID != "b" || m.Lyric == nil || m.Lyric.PlainLyrics != "new text" || m.LyricLoading {
		t.Fatal("late response replaced current lyrics")
	}
	id := m.LyricID
	m.followLyricsFor(b, false)
	m.LyricFollow = false
	m.followLyricsFor(a, false)
	if m.LyricID != id {
		t.Fatal("same track or explicitly selected lyrics were reloaded")
	}
	m.followLyricsFor(a, true)
	third := receive()
	if !m.LyricFollow || third.query.Title != "First" {
		t.Fatal("changing the playing track did not replace explicitly selected lyrics")
	}
	third.result <- &lyrics.Record{PlainLyrics: "first"}
	apply()
	// Returning through history after a track change must also refresh.
	m.Page, m.ActiveTrack, m.HasActive, m.LyricFollow = "full", b, true, true
	m.GoPage("lyrics")
	fourth := receive()
	if fourth.query.Title != "Second" || m.LyricTrack.ID != "b" {
		t.Fatal("returning to lyrics kept the previous track")
	}
	fourth.result <- &lyrics.Record{PlainLyrics: "second again"}
	apply()
}
