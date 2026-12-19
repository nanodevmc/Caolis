package lyrics

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveLyricsLookup(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact lyrics providers")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	record, err := NewProvider().Lookup(ctx, Query{Title: "Get Lucky", Artist: "Daft Punk"})
	if err != nil || record == nil || !hasLyrics(*record) {
		t.Fatalf("lyrics lookup failed: source=%v err=%v", record != nil, err)
	}
	t.Logf("lyrics source: %s", record.Source)
}

func TestLiveZaycevLyrics(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact Zaycev")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	record, err := NewProvider().lookupZaycev(ctx, Query{Title: "вредные привычки", Artist: "madk1d"})
	if err != nil || record == nil || !hasLyrics(*record) {
		t.Fatalf("published lyrics unavailable: found=%t err=%v", record != nil, err)
	}
}

func TestLiveRussianTitle(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact public lyrics providers")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	p := NewProvider()
	record, err := p.Lookup(ctx, Query{Title: "Ты чё обиделась (hitmo.net)", Artist: "Madk1d, Тёмный принц"})
	if err != nil || record == nil || !hasLyrics(*record) {
		t.Fatalf("lyrics unavailable: found=%t err=%v", record != nil, err)
	}
	t.Logf("matched %q via %s", record.TrackName, record.Source)
}
