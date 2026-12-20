package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataDirectoryMigrationPreservesOriginal(t *testing.T) {
	base := t.TempDir()
	old := filepath.Join(base, "CaolisPrevious")
	if err := os.MkdirAll(old, 0700); err != nil {
		t.Fatal(err)
	}
	settings := []byte(`{"musicFolders":[],"quickActions":[],"theme":"dark-lime","language":"ru"}`)
	for name, data := range map[string][]byte{"settings.json": settings, "session.json": []byte("session")} {
		if err := os.WriteFile(filepath.Join(old, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := PrepareDataDirectory(base)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{old, root} {
		data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
		if err != nil || string(data) != string(settings) {
			t.Fatalf("settings in %s: %v", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "settings.json"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDataDirectory(base); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "settings.json"))
	if string(data) != "new" {
		t.Fatal("existing settings were overwritten")
	}
}
