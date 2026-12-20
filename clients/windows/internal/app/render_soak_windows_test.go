//go:build windows

package app

import (
	"runtime"
	"syscall"
	"testing"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

var getGUIResources = syscall.NewLazyDLL("user32.dll").NewProc("GetGuiResources")

func gdiResources(t testing.TB) uintptr {
	t.Helper()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatal(err)
	}
	count, _, _ := getGUIResources.Call(uintptr(process), 0)
	if count == 0 {
		t.Fatal("could not measure GDI resources")
	}
	return count
}

func TestRendererRepeatedFramesDoesNotLeakGDI(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := walk.NewMainWindow() // hidden, with no audio output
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
	v := view{page: "home", lang: "ru", theme: "dark-lime", playing: true}
	s := buildScene(v, 1200, 720)
	p := colorscheme.Colors(v.theme)
	for i := 0; i < 5; i++ {
		r.paint(canvas, s, walk.Rectangle{}, "", p, v.levels, true, 0, "", 1, 200)
	}
	before := gdiResources(t)
	frames := 500
	if testing.Short() {
		// Race-instrumented GDI drawing is much slower. The regular test and
		// the opt-in visual soak cover the longer runs.
		frames = 20
	}
	for i := 0; i < frames; i++ {
		v.levels[i%len(v.levels)] = float64(i%100) / 100
		r.paint(canvas, s, walk.Rectangle{}, "", p, v.levels, true, float64(i)/10, "", float64(i%200), 200)
	}
	if after := gdiResources(t); after > before+4 {
		t.Fatalf("GDI handles grew from %d to %d over %d frames", before, after, frames)
	}
}

func BenchmarkRenderWave(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := walk.NewMainWindow()
	if err != nil {
		b.Fatal(err)
	}
	defer window.Dispose()
	window.SetSuspended(true)
	r, err := newRenderer(func(f func()) { f() }, func() {}, func(string) (artData, bool) { return artData{}, false })
	if err != nil {
		b.Fatal(err)
	}
	defer r.close()
	bitmap, err := walk.NewBitmapForDPI(walk.Size{Width: 1200, Height: 100}, 96)
	if err != nil {
		b.Fatal(err)
	}
	defer bitmap.Dispose()
	canvas, err := walk.NewCanvasFromImage(bitmap)
	if err != nil {
		b.Fatal(err)
	}
	defer canvas.Dispose()
	s := scene{items: []element{{kind: "wave", box: rect{0, 0, 1200, 100}, text: "player", color: "accent"}}}
	p := colorscheme.Colors("dark-lime")
	var levels [64]float64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		levels[i%len(levels)] = float64(i%100) / 100
		r.paint(canvas, s, walk.Rectangle{}, "", p, levels, true, 0, "", 0, 0)
	}
}
