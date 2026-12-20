//go:build windows

package ui

import (
	"fmt"
	"image"
	"runtime"
	"testing"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

func TestTrackPageScrollClipsRendering(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := walk.NewMainWindow() // Hidden, with no audio device.
	if err != nil {
		t.Fatal(err)
	}
	defer window.Dispose()
	window.SetSuspended(true)
	r, err := NewRenderer(func(f func()) { f() }, func() {}, func(string) (ArtData, bool) { return ArtData{}, false })
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	tracks := make([]domain.Track, 100)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Track %d", i), Artist: "Artist", Path: "test.mp3"}
	}
	v := View{Page: "home", Lang: "en", Theme: "dark-lime", Tracks: tracks, Current: tracks[0], HasCurrent: true}
	render := func(offset int) (*image.RGBA, Scene) {
		t.Helper()
		v.Scroll = offset
		s := BuildScene(v, 1200, 720)
		bitmap, err := walk.NewBitmapForDPI(walk.Size{Width: 1200, Height: 720}, 96)
		if err != nil {
			t.Fatal(err)
		}
		defer bitmap.Dispose()
		canvas, err := walk.NewCanvasFromImage(bitmap)
		if err != nil {
			t.Fatal(err)
		}
		defer canvas.Dispose()
		r.Paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors(v.Theme), v.Levels, false, 0, "", 0, 0)
		im, err := canvasImage(canvas)
		if err != nil {
			t.Fatal(err)
		}
		return im, s
	}
	first, s := render(0)
	second, _ := render(230)
	changed := false
	for y := 0; y < 720; y++ {
		for x := s.ScrollArea.X; x < s.ScrollArea.X+s.ScrollArea.W; x++ {
			different := first.RGBAAt(x, y) != second.RGBAAt(x, y)
			if s.ScrollArea.Has(x, y) {
				changed = changed || different
			} else if different {
				t.Fatalf("scroll changed fixed UI at %d,%d", x, y)
			}
		}
	}
	if !changed {
		t.Fatal("scroll did not change the page content")
	}
}
