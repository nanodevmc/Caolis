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
