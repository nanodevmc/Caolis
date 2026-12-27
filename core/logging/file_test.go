package logging

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactURLs(t *testing.T) {
	var out bytes.Buffer
	writer := RedactURLs(&out)
	line := []byte(`update check: Get "https://example.org/audio?token=secret": EOF`)
	n, err := writer.Write(line)
	if err != nil || n != len(line) {
		t.Fatalf("write = %d, %v", n, err)
	}
	if strings.Contains(out.String(), "secret") || strings.Contains(out.String(), "example.org") ||
		!strings.Contains(out.String(), "EOF") {
		t.Fatalf("unexpected redacted output: %s", out.String())
	}
}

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
