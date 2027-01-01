package domain

import (
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestCleanTrackMetadataRepairsMojibake(t *testing.T) {
	const title = "Ты чё обиделась"
	broken, err := charmap.Windows1251.NewDecoder().String(title)
	if err != nil {
		t.Fatal(err)
	}
	got := CleanTrackMetadata(Track{Title: broken, Artist: broken, Artists: []string{broken}})
	if got.Title != title || got.Artist != title || len(got.Artists) != 1 || got.Artists[0] != title {
		t.Fatalf("unexpected repaired metadata: %+v", got)
	}
}

func TestCleanTrackMetadataPreservesValidScripts(t *testing.T) {
	for _, title := range []string{"東京の歌", "周杰倫", "Солнце", "Café", "AC/DC", "Счастье 東京"} {
		got := CleanTrackMetadata(Track{Title: title})
		if got.Title != title || CleanTrackMetadata(got).Title != title {
			t.Errorf("changed valid title %q to %q", title, got.Title)
		}
	}
}

func TestMetadataKey(t *testing.T) {
	if MetadataKey("ВСЁ сложно!") != MetadataKey("все-сложно") {
		t.Fatal("equivalent spelling did not match")
	}
}
