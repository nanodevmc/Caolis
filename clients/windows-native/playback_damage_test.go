package main

import "testing"

func TestSeekPixel(t *testing.T) {
	for _, tc := range []struct {
		position, duration float64
		width, want        int
	}{
		{0, 100, 200, 0}, {25, 100, 200, 50}, {101, 100, 200, 200},
		{-1, 100, 200, 0}, {1, 0, 200, 0}, {1, 100, 0, 0},
	} {
		if got := seekPixel(tc.position, tc.duration, tc.width); got != tc.want {
			t.Errorf("seekPixel(%v, %v, %d) = %d, want %d", tc.position, tc.duration, tc.width, got, tc.want)
		}
	}
}
