//go:build windows

package app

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
	r, err := newRenderer(func(f func()) { f() }, func() {}, func(string) (artData, bool) { return artData{}, false })
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	tracks := make([]domain.Track, 100)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Track %d", i), Artist: "Artist", Path: "test.mp3"}
	}
	v := view{page: "home", lang: "en", theme: "dark-lime", tracks: tracks, current: tracks[0], hasCurrent: true}
	render := func(offset int) (*image.RGBA, scene) {
		t.Helper()
		v.scroll = offset
		s := buildScene(v, 1200, 720)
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
		r.paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors(v.theme), v.levels, false, 0, "", 0, 0)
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
		for x := s.scrollArea.X; x < s.scrollArea.X+s.scrollArea.W; x++ {
			different := first.RGBAAt(x, y) != second.RGBAAt(x, y)
			if s.scrollArea.has(x, y) {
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
