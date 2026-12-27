package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanFindsSupportedAudioAndSkipsOtherFiles(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"Mira Sol - Green Light.FLAC", "Untitled.mp3", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tracks, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 {
		t.Fatalf("got %d tracks, want 2", len(tracks))
	}
	var found bool
	for _, track := range tracks {
		if track.Artist == "Mira Sol" && track.Title == "Green Light" {
			found = true
			if track.ID == "" || track.Source != "local" {
				t.Fatalf("track identity/source not set: %#v", track)
			}
		}
	}
	if !found {
		t.Fatalf("Mira Sol — Green Light not found: %#v", tracks)
	}
}

func TestScanSkipsHiddenDirectories(t *testing.T) {
	root := t.TempDir()
	hidden := filepath.Join(root, ".private")
	if err := os.Mkdir(hidden, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hidden, "Hidden.mp3"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	tracks, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 0 {
		t.Fatalf("got %d hidden tracks, want 0", len(tracks))
	}
}

func TestSplitFilenameWithoutArtist(t *testing.T) {
	artist, title := splitFilename("  Refrain  ")
	if artist != "" || title != "Refrain" {
		t.Fatalf("got artist %q title %q", artist, title)
	}
}
