//go:build windows

package ui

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
	r, err := NewRenderer(func(f func()) { f() }, func() {}, func(string) (ArtData, bool) { return ArtData{}, false })
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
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
	v := View{Page: "home", Lang: "ru", Theme: "dark-lime", Playing: true}
	s := BuildScene(v, 1200, 720)
	p := colorscheme.Colors(v.Theme)
	for i := 0; i < 5; i++ {
		r.Paint(canvas, s, walk.Rectangle{}, "", p, v.Levels, true, 0, "", 1, 200)
	}
	before := gdiResources(t)
	frames := 500
	if testing.Short() {
		// Race-instrumented GDI drawing is much slower. The regular test and
		// the opt-in visual soak cover the longer runs.
		frames = 20
	}
	for i := 0; i < frames; i++ {
		v.Levels[i%len(v.Levels)] = float64(i%100) / 100
		r.Paint(canvas, s, walk.Rectangle{}, "", p, v.Levels, true, float64(i)/10, "", float64(i%200), 200)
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
	r, err := NewRenderer(func(f func()) { f() }, func() {}, func(string) (ArtData, bool) { return ArtData{}, false })
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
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
	s := Scene{Items: []Element{{Kind: "wave", Box: Rect{0, 0, 1200, 100}, Text: "player", color: "accent"}}}
	p := colorscheme.Colors("dark-lime")
	var levels [64]float64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		levels[i%len(levels)] = float64(i%100) / 100
		r.Paint(canvas, s, walk.Rectangle{}, "", p, levels, true, 0, "", 0, 0)
	}
}
