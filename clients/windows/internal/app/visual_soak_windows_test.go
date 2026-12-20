//go:build windows

package app

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

// TestWindowsVisualSoak exercises the real GDI renderer and PCM conversion
// without a visible window, network requests or an audio device.
func TestWindowsVisualSoak(t *testing.T) {
	raw := os.Getenv("CAOLIS_SOAK_DURATION")
	if raw == "" {
		t.Skip("set CAOLIS_SOAK_DURATION to run the offscreen soak test")
	}
	duration, err := time.ParseDuration(raw)
	if err != nil || duration <= 0 {
		t.Fatalf("invalid soak duration %q", raw)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer window.Dispose()
	r, err := newRenderer(func(f func()) { f() }, func() {}, func(string) (artData, bool) { return artData{}, false })
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	bm, err := walk.NewBitmapForDPI(walk.Size{Width: 1200, Height: 720}, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer bm.Dispose()
	canvas, err := walk.NewCanvasFromImage(bm)
	if err != nil {
		t.Fatal(err)
	}
	defer canvas.Dispose()
	pages := []string{"home", "search", "wave", "library", "artist", "settings", "themes", "profile", "full", "lyrics"}
	themes := []string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"}
	track := domain.Track{ID: "fixture", Title: "Длинное название трека для проверки интерфейса", Artist: "Test artist", Path: "fixture.wav"}
	tracks := make([]domain.Track, 40)
	for i := range tracks {
		tracks[i] = track
		tracks[i].ID = fmt.Sprintf("fixture-%d", i)
	}
	lines := make([]lyricLine, 150)
	for i := range lines {
		lines[i] = lyricLine{at: float64(i * 3), text: "Строка текста песни для проверки переноса и прокрутки"}
	}
	wrapped, starts := wrapLyrics(lines, 508, 16)
	frame := func(index, width, height int) {
		page := pages[(index/10)%len(pages)]
		theme := themes[(index/100)%len(themes)]
		lang := "ru"
		if (index/400)%2 != 0 {
			lang = "en"
		}
		v := view{page: page, lang: lang, theme: theme, current: track, hasCurrent: true, tracks: tracks, artist: track.Artist, artistSummary: "Описание исполнителя", profile: "Listener", overlayPage: "home", lyricTitle: track.Title, lyricArtist: track.Artist, lyricLines: lines, wrappedLyrics: wrapped, lyricStarts: starts, lyricsWrapped: true, playing: true, duration: 300, position: float64(index % 300), scroll: index % 20, volume: .7, profileLanguages: []string{"Русский · 20", "Английский · 10"}}
		for i := range v.levels {
			v.levels[i] = .5 + .45*math.Sin(float64(index+i)*.15)
		}
		s := buildScene(v, width, height)
		r.paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors(theme), v.levels, true, 0, "", v.position, v.duration)
	}
	// Warm the same fonts, palettes and controls used during the run.
	for _, width := range []int{800, 1200} {
		for _, langOffset := range []int{0, 400} {
			for theme := range themes {
				for page := range pages {
					frame(langOffset+theme*100+page*10, width, 720)
				}
			}
		}
	}
	runtime.GC()
	var baseline runtime.MemStats
	runtime.ReadMemStats(&baseline)
	initialGDI, initialGo := gdiResources(t), runtime.NumGoroutine()
	pcm := syntheticPCM(0)
	buf := make([]byte, 8192)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	end := time.NewTimer(duration)
	defer end.Stop()
	report := time.NewTicker(5 * time.Minute)
	defer report.Stop()
	frameCount := 0
	check := func() {
		runtime.GC()
		var current runtime.MemStats
		runtime.ReadMemStats(&current)
		gdiCount, goroutines := gdiResources(t), runtime.NumGoroutine()
		t.Logf("frames=%d GDI=%d goroutines=%d heap=%d MiB", frameCount, gdiCount, goroutines, current.HeapAlloc>>20)
		if gdiCount > initialGDI+16 || goroutines > initialGo+8 || current.HeapAlloc > baseline.HeapAlloc+(96<<20) {
			t.Errorf("resource growth: GDI %d→%d, goroutines %d→%d, heap %d→%d", initialGDI, gdiCount, initialGo, goroutines, baseline.HeapAlloc, current.HeapAlloc)
		}
	}
	for {
		select {
		case <-ticker.C:
			width := 1200
			if frameCount%200 < 100 {
				width = 800
			}
			frame(frameCount, width, 720)
			if _, err := pcm.Read(buf); err != nil {
				t.Fatal(err)
			}
			frameCount++
		case <-report.C:
			check()
		case <-end.C:
			check()
			return
		}
	}
}
