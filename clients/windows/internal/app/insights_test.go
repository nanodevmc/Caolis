package app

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
	if slideOffset(500, 0, true) != 500 || slideOffset(500, playerTransitionDuration, true) != 0 || slideOffset(500, playerTransitionDuration, false) != 500 {
		t.Fatal("invalid transition endpoints")
	}
	s := scene{width: 100, height: 100, items: []element{{kind: "panel", box: rect{0, 0, 100, 100}}}}
	shifted := slideScene(s, 50)
	if shifted.items[0].box.Y != 50 || s.items[0].box.Y != 0 {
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
			v := view{page: "wave", lang: lang}
			v.tracks = append(v.tracks, domain.Track{ID: "long", Title: strings.Repeat("Очень длинное название ", 20), Artist: "Artist"})
			s := buildScene(v, width, 700)
			if len(s.items) == 0 {
				t.Fatalf("empty scene %d %s", width, lang)
			}
			for _, e := range s.items {
				if e.box.W < 0 || e.box.H < 0 {
					t.Fatalf("invalid element: %+v", e)
				}
			}
		}
	}
}
