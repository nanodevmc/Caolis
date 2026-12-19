package domain

import "testing"

func TestTrackSearchTitle(t *testing.T) {
	for input, want := range map[string]string{
		"  Династия (prod. by VHS)  ":  "Династия",
		"Song [Official Audio] (Live)": "Song",
		"Song (mix [2025]) Part 2":     "Song Part 2",
		"Песня（версия）":                "Песня",
		"Song (unfinished":             "Song (unfinished",
		"(Untitled)":                   "(Untitled)",
		"":                             "",
	} {
		if got := TrackSearchTitle(input); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

func TestTrackTitlePartsPreservesAnnotationsSeparately(t *testing.T) {
	title, notes := TrackTitleParts("Ты чё обиделась (hitmo.net) [Official Audio]")
	if title != "Ты чё обиделась" || len(notes) != 2 || notes[0] != "hitmo.net" || notes[1] != "Official Audio" {
		t.Fatalf("title=%q annotations=%q", title, notes)
	}
	title, notes = TrackTitleParts("Song (mix [2025]) Part 2")
	if title != "Song Part 2" || len(notes) != 1 || notes[0] != "mix [2025]" {
		t.Fatalf("nested title=%q annotations=%q", title, notes)
	}
}
