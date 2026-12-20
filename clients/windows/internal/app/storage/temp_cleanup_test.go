//go:build windows

package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNextCleanupUsesLocalNoonAndCatchesUp(t *testing.T) {
	loc := time.FixedZone("local", 3*60*60)
	morning := time.Date(2026, 12, 19, 9, 0, 0, 0, loc)
	noon := time.Date(2026, 12, 19, 12, 0, 0, 0, loc)
	for _, tc := range []struct {
		now  time.Time
		last string
		want time.Time
	}{
		{morning, "2026-12-18", noon},
		{morning, "", morning},
		{noon.Add(time.Hour), "2026-12-18", noon.Add(time.Hour)},
		{morning, "2026-12-19", noon.AddDate(0, 0, 1)},
	} {
		if got := nextCleanup(tc.now, tc.last); !got.Equal(tc.want) {
			t.Errorf("nextCleanup(%v, %q) = %v, want %v", tc.now, tc.last, got, tc.want)
		}
	}
}

func TestCleanFontDirectoriesOnlyRemovesOwnedOldFiles(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := now.Add(-2 * time.Hour)
	for _, name := range []string{"caolis-font-1", "caolis-font-2", "caolis-font-3", "caolis-font-4", "caolis-font-other"} {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "caolis.ico"), []byte("icon"), 0600); err != nil {
			t.Fatal(err)
		}
		if name == "caolis-font-3" {
			if err := os.WriteFile(filepath.Join(dir, "user.txt"), []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if name != "caolis-font-4" {
			files, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				if err := os.Chtimes(filepath.Join(dir, file.Name()), old, old); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chtimes(dir, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := cleanFontDirectories(root, filepath.Join(root, "caolis-font-2"), now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "caolis-font-1")); !os.IsNotExist(err) {
		t.Fatal("old owned directory remains")
	}
	for _, name := range []string{"caolis-font-2", "caolis-font-3", "caolis-font-4", "caolis-font-other"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("%s was removed: %v", name, err)
		}
	}
}
