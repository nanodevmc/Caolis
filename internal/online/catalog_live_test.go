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
