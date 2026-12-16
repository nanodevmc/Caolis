package online

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveCatalogSources(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact public catalogs")
	}
	for _, source := range []string{"audius", "commons", "deezer", "itunes", "archive"} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			tracks, err := NewCatalog().SearchSource(ctx, "piano", source)
			if err != nil || len(tracks) == 0 {
				t.Fatalf("source=%s results=%d err=%v", source, len(tracks), err)
			}
			t.Logf("%s returned %d results", source, len(tracks))
		})
	}
}

func TestLiveZaycev(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact Zaycev")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	c := NewCatalog()
	tracks, err := c.SearchSource(ctx, "madk1d", "zaycev")
	if err != nil || len(tracks) == 0 {
		t.Fatalf("results=%d err=%v", len(tracks), err)
	}
	for _, track := range tracks {
		text, err := c.ZaycevLyrics(ctx, track.PageURL)
		if err == nil && text != "" {
			t.Logf("found %d tracks and a published lyric", len(tracks))
			return
		}
	}
	t.Fatal("no published lyrics found among search results")
}

func TestLiveArtistInfo(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact artist sources")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	info, err := NewCatalog().LookupArtist(ctx, "madk1d", "ru")
	if err != nil || info == nil || (info.Summary == "" && info.ArtworkURL == "") {
		t.Fatalf("artist details unavailable: found=%t err=%v", info != nil, err)
	}
	t.Logf("artist source=%s artwork=%t summary=%t", info.Source, info.ArtworkURL != "", info.Summary != "")
}
