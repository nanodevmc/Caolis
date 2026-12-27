package ui

import (
	"testing"

	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func TestLyricLayoutCacheRefreshesReplacedText(t *testing.T) {
	var cache LyricLayoutCache
	cache.Prepare(1, 200, []lyrictext.Line{{At: 0, Text: "old"}})
	cache.Prepare(1, 200, []lyrictext.Line{{At: 0, Text: "new"}})
	if len(cache.Rows) != 1 || cache.Rows[0].text != "new" {
		t.Fatalf("stale lyric layout: %+v", cache.Rows)
	}
}
