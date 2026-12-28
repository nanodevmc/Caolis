package ui

import (
	"math"
	"testing"
)

func TestSeekBarRemainsVisibleWhileDurationIsUnknown(t *testing.T) {
	for _, duration := range []float64{0, math.NaN(), math.Inf(1), 180} {
		scene := BuildScene(View{Page: "home", HasCurrent: true, Duration: duration}, 1200, 720)
		found := false
		for _, element := range scene.Items {
			if element.Kind == "seekbar" {
				found = true
				action, _ := scene.Hit(element.Box.X+element.Box.W/2, element.Box.Y+element.Box.H/2)
				if action != "seek" {
					t.Fatalf("seek bar is not interactive: %q", action)
				}
			}
		}
		if !found {
			t.Errorf("seek bar missing for duration %v", duration)
		}
	}
}
