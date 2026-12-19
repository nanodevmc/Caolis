package maintenance

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanPartialsOnlyRemovesOldOwnedFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	for _, name := range []string{".partial-123", "stream-456.part", "download-789.part", "stream-abc.part", "song.mp3", "stream-111.part"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
		age := 48 * time.Hour
		if name == "stream-111.part" {
			age = time.Hour
		}
		if err := os.Chtimes(path, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "stream-222.part"), 0700); err != nil {
		t.Fatal(err)
	}
	count, err := CleanPartials(dir, now)
	if err != nil || count != 3 {
		t.Fatalf("removed %d: %v", count, err)
	}
	for _, name := range []string{"stream-abc.part", "song.mp3", "stream-111.part", "stream-222.part"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("removed %s: %v", name, err)
		}
	}
}
