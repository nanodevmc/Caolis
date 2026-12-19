//go:build windows

package main

import (
	"testing"

	"github.com/lxn/win"
)

func TestMiniResizeEdgesAndBounds(t *testing.T) {
	for _, tc := range []struct{ x, y, want int }{
		{0, 0, win.HTTOPLEFT}, {339, 0, win.HTTOPRIGHT},
		{0, 183, win.HTBOTTOMLEFT}, {339, 183, win.HTBOTTOMRIGHT},
		{0, 90, win.HTLEFT}, {339, 90, win.HTRIGHT}, {100, 0, win.HTTOP},
		{100, 183, win.HTBOTTOM}, {100, 40, 0},
	} {
		if got := miniResizeEdge(tc.x, tc.y, 340, 184); got != tc.want {
			t.Errorf("(%d,%d): got %d want %d", tc.x, tc.y, got, tc.want)
		}
	}
	start := miniResizeState{edge: win.HTTOPLEFT, bounds: win.RECT{Left: 100, Top: 100, Right: 440, Bottom: 284}, cursor: win.POINT{X: 100, Y: 100}}
	got := miniResizeBounds(start, win.POINT{X: 500, Y: 500}, 300, 180, 500, 250)
	if got.Left != 140 || got.Top != 104 || got.Right != 440 || got.Bottom != 284 {
		t.Fatalf("minimum size not respected: %+v", got)
	}
	got = miniResizeBounds(start, win.POINT{X: -500, Y: -500}, 300, 180, 500, 250)
	if got.Left != -60 || got.Top != 34 || got.Right != 440 || got.Bottom != 284 {
		t.Fatalf("maximum size not respected: %+v", got)
	}
}

func TestMiniInitialBoundsUsesMonitorWorkArea(t *testing.T) {
	area := win.RECT{Left: -1920, Top: -100, Right: 0, Bottom: 940}
	got := miniInitialBounds(area, 340, 184, 20)
	want := win.RECT{Left: -360, Top: 736, Right: -20, Bottom: 920}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	got = miniInitialBounds(win.RECT{Left: 10, Top: 20, Right: 310, Bottom: 200}, 340, 184, 20)
	if got.Left != 10 || got.Top != 20 {
		t.Fatalf("small work area placed window outside its origin: %+v", got)
	}
}
