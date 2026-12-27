package online

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	caolis "github.com/nanodevmc/caolis"
)

func TestLiveCatalogSources(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to contact public catalogs")
	}
	for _, source := range []string{"audius", "commons", "archive"} {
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

func TestLiveZaycevPlayback(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("set CAOLIS_LIVE_TEST=1 to test playback")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c := NewCatalog()
	tracks, err := c.SearchSource(ctx, "madk1d", "zaycev")
	if err != nil || len(tracks) == 0 {
		t.Fatalf("search: %v", err)
	}
	id, ok := ZaycevStreamID(tracks[0].StreamURL)
	if !ok {
		t.Fatal("missing resolver")
	}
	address, err := c.ResolveZaycevStream(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=0-31")
	req.Header.Set("User-Agent", caolis.BrowserUserAgent())
	req.Header.Set("Referer", "https://zaycev.net/")
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSHandshakeTimeout = 5 * time.Second
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport}
	var resp *http.Response
	for attempt := 0; attempt < 4; attempt++ {
		resp, err = client.Do(req.Clone(ctx))
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("audio range: HTTP %d", resp.StatusCode)
	}
	t.Logf("full stream responds with %s", resp.Header.Get("Content-Type"))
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
