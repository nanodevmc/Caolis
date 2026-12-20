package model

import (
	ui "github.com/nanodevmc/caolis/windows/internal/app/ui"
)

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/artwork"
	"github.com/nanodevmc/caolis/windows/internal/app/wave"
)

func TestArtworkUsageKeepsRecentlyUsed(t *testing.T) {
	var u artwork.Usage
	u.Touch("a")
	u.Touch("b")
	u.Touch("c")
	u.Touch("a")
	if got := u.Oldest(); got != "b" {
		t.Fatalf("oldest = %q", got)
	}
	u.Remove("b")
	if got := u.Oldest(); got != "c" {
		t.Fatalf("oldest = %q", got)
	}
}

func TestWaveAndTransitionBounds(t *testing.T) {
	for i := 0; i <= 1000; i++ {
		x := float64(i) / 1000
		if diff := math.Abs(wave.FastAmplitude(x) - wave.Amplitude(x)); diff > .008 {
			t.Fatalf("wave error %v at %v", diff, x)
		}
	}
	var target [64]float64
	target[10] = 1
	smoothed := wave.Smooth([64]float64{}, target, 16*time.Millisecond)
	if smoothed[10] <= 0 || smoothed[10] >= 1 || smoothed[9] != 0 {
		t.Fatal(smoothed)
	}
	if ui.SlideOffset(500, 0, true) != 500 || ui.SlideOffset(500, ui.PlayerTransitionDuration, true) != 0 || ui.SlideOffset(500, ui.PlayerTransitionDuration, false) != 500 {
		t.Fatal("invalid transition endpoints")
	}
	s := ui.Scene{Width: 100, Height: 100, Items: []ui.Element{{Kind: "panel", Box: ui.Rect{X: 0, Y: 0, W: 100, H: 100}}}}
	shifted := ui.SlideScene(s, 50)
	if shifted.Items[0].Box.Y != 50 || s.Items[0].Box.Y != 0 {
		t.Fatal("scene was mutated")
	}
}

func TestDiagnosticsAndLongTitles(t *testing.T) {
	lines := diagnosticLines(audioDiagnostics{Underruns: 2, Buffered: time.Second}, map[string]searchDiagnostic{"zaycev": {Count: 7, Done: true}}, "ru")
	if len(lines) != 7 {
		t.Fatalf("diagnostics: %v", lines)
	}
	for _, width := range []int{600, 800, 1366} {
		for _, lang := range []string{"en", "ru"} {
			v := ui.View{Page: "wave", Lang: lang}
			v.Tracks = append(v.Tracks, domain.Track{ID: "long", Title: strings.Repeat("Очень длинное название ", 20), Artist: "Artist"})
			s := ui.BuildScene(v, width, 700)
			if len(s.Items) == 0 {
				t.Fatalf("empty scene %d %s", width, lang)
			}
			for _, e := range s.Items {
				if e.Box.W < 0 || e.Box.H < 0 {
					t.Fatalf("invalid element: %+v", e)
				}
			}
		}
	}
}
