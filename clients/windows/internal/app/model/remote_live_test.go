package model

import (
	"context"
	"errors"
	"io"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/online"
)

// Opt in to a real provider check with CAOLIS_LIVE_TEST=1.
func TestLiveArtistPlayback(t *testing.T) {
	if os.Getenv("CAOLIS_LIVE_TEST") != "1" {
		t.Skip("live provider test")
	}
	m := &Model{Root: t.TempDir(), Remote: online.NewCatalog()}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	tracks, err := m.Remote.SearchSource(ctx, "CUPSIZE", "zaycev")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Zaycev returned %d tracks", len(tracks))
	played, attempted := 0, 0
	for _, track := range tracks {
		if !strings.Contains(strings.ToLower(track.Artist), "cupsize") {
			continue
		}
		attempted++
		if attempted > 5 {
			break
		}
		trackCtx, stop := context.WithTimeout(ctx, 15*time.Second)
		start := time.Now()
		source, err := m.openTrack(trackCtx, track, 0)
		if err == nil {
			_, err = io.ReadFull(source, make([]byte, 4096))
			source.abort()
			_ = source.decoder.Close()
		}
		stop()
		if err != nil {
			var networkErr *url.Error
			if errors.As(err, &networkErr) {
				err = networkErr.Err
			}
			t.Logf("%s: failed after %v: %v", track.Title, time.Since(start).Round(time.Millisecond), err)
			continue
		}
		t.Logf("%s: PCM ready after %v", track.Title, time.Since(start).Round(time.Millisecond))
		played++
		if played == 3 {
			break
		}
	}
	if played == 0 {
		t.Fatal("no playable artist tracks")
	}
}
