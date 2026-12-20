//go:build windows

package ui

import (
	lyrictext "github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/model"
)

// TestWindowsVisualSoak exercises the GDI renderer and PCM level measurement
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
	r, err := NewRenderer(func(f func()) { f() }, func() {}, func(string) (ArtData, bool) { return ArtData{}, false })
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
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
	lines := make([]lyrictext.Line, 150)
	for i := range lines {
		lines[i] = lyrictext.Line{At: float64(i * 3), Text: "Строка текста песни для проверки переноса и прокрутки"}
	}
	wrapped, starts := wrapLyrics(lines, 508, 16)
	var output model.AudioOutput
	pcm := make([]byte, model.SampleRate/30*model.BytesPerFrame)
	frame := func(index, width, height int) {
		page := pages[(index/10)%len(pages)]
		theme := themes[(index/100)%len(themes)]
		lang := "ru"
		if (index/400)%2 != 0 {
			lang = "en"
		}
		v := View{Page: page, Lang: lang, Theme: theme, Current: track, HasCurrent: true, Tracks: tracks, Artist: track.Artist, ArtistSummary: "Описание исполнителя", Profile: "Listener", OverlayPage: "home", LyricTitle: track.Title, LyricArtist: track.Artist, LyricLines: lines, WrappedLyrics: wrapped, LyricStarts: starts, LyricsWrapped: true, Playing: true, Duration: 300, Position: float64(index % 300), Scroll: index % 20, Volume: .7, ProfileLanguages: []string{"Русский · 20", "Английский · 10"}}
		for i := 0; i+3 < len(pcm); i += model.BytesPerFrame {
			phase := float64(index) + float64(i)/float64(model.BytesPerFrame)
			sample := uint16(int16(26000 * math.Sin(phase*.12) * math.Sin(phase*.025)))
			binary.LittleEndian.PutUint16(pcm[i:], sample)
			binary.LittleEndian.PutUint16(pcm[i+2:], sample)
		}
		output.Measure(pcm)
		for i := range v.Levels {
			v.Levels[i] = output.Levels[(output.LevelIndex+1+i)%len(output.Levels)]
		}
		s := BuildScene(v, width, height)
		r.Paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors(theme), v.Levels, true, 0, "", v.Position, v.Duration)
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
			frameCount++
		case <-report.C:
			check()
		case <-end.C:
			check()
			return
		}
	}
}
