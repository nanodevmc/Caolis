package ui

import ()

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func TestLyricLinesFallbackAndBoundExpansion(t *testing.T) {
	lines := lyrictext.Parse(&lyrics.Record{SyncedLyrics: "invalid timestamps", PlainLyrics: "First\nSecond"})
	if len(lines) != 2 || lines[0].At != -1 || lines[1].Text != "Second" {
		t.Fatalf("plain fallback: %+v", lines)
	}
	text := strings.Repeat("[00:01]", lyrictext.MaxLines) + strings.Repeat("я", lyrictext.MaxBytes)
	lines = lyrictext.Parse(&lyrics.Record{SyncedLyrics: text})
	var expanded int
	for _, line := range lines {
		expanded += len(line.Text)
		if !utf8.ValidString(line.Text) {
			t.Fatal("truncated text contains an incomplete rune")
		}
	}
	if len(lines) == 0 || len(lines) > lyrictext.MaxLines || expanded > lyrictext.MaxBytes {
		t.Fatalf("unbounded lyrics: %d lines, %d bytes", len(lines), expanded)
	}
}

func FuzzLyricLayout(f *testing.F) {
	f.Add("[00:01.20]First\n[00:02.30]Second", uint16(560))
	f.Add("Длинная строка песни\n[01:02.003]ещё одна", uint16(280))
	f.Fuzz(func(t *testing.T, text string, width uint16) {
		if len(text) > 65536 {
			text = text[:65536]
		}
		lines := lyrictext.Parse(&lyrics.Record{SyncedLyrics: text})
		w := int(width%900) + 60
		rows, starts := wrapLyrics(lines, w, 16)
		if len(starts) != len(lines) {
			t.Fatal("missing source indices")
		}
		for i, start := range starts {
			if start < 0 || start >= len(rows) || rows[start].source != i ||
				(i > 0 && start <= starts[i-1]) {
				t.Fatalf("invalid row mapping: %v", starts)
			}
		}
	})
}
