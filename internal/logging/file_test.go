package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileWritesAndRotatesAtSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "caolis.log")
	file, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("first entry\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte(strings.Repeat("x", maxFileSize))); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	for _, candidate := range []string{path, path + ".1"} {
		if _, err := os.Stat(candidate); err != nil {
			t.Fatalf("expected log file %q: %v", candidate, err)
		}
	}
	rotated, err := os.ReadFile(path + ".1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rotated), "first entry") {
		t.Fatal("rotation did not preserve the previous log entry")
	}
}
