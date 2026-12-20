//go:build windows

package app

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/artwork"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

func canvasImage(c *walk.Canvas) (*image.RGBA, error) {
	h, _, _ := gdi.NewProc("GetCurrentObject").Call(uintptr(c.HDC()), 7) // OBJ_BITMAP
	var dib win.DIBSECTION
	if h == 0 || win.GetObject(win.HGDIOBJ(h), unsafe.Sizeof(dib), unsafe.Pointer(&dib)) == 0 || dib.DsBm.BmBits == nil {
		return nil, fmt.Errorf("cannot read canvas bitmap")
	}
	win.GdiFlush()
	w, height, stride := int(dib.DsBm.BmWidth), int(dib.DsBm.BmHeight), int(dib.DsBm.BmWidthBytes)
	if w <= 0 || height <= 0 || stride < w*4 || dib.DsBm.BmBitsPixel != 32 {
		return nil, fmt.Errorf("unexpected bitmap geometry")
	}
	pixels := unsafe.Slice((*byte)(dib.DsBm.BmBits), stride*height)
	im := image.NewRGBA(image.Rect(0, 0, w, height))
	for y := 0; y < height; y++ {
		sourceY := y
		if dib.DsBmih.BiHeight > 0 {
			sourceY = height - 1 - y
		}
		for x := 0; x < w; x++ {
			i := sourceY*stride + x*4
			im.SetRGBA(x, y, color.RGBA{R: pixels[i+2], G: pixels[i+1], B: pixels[i], A: 255})
		}
	}
	return im, nil
}

// Render real scenes into GDI bitmaps without showing a window or opening audio.
// Set CAOLIS_VISUAL_QA to a directory to also export the rendered fixtures.
func TestRenderScenesOffscreen(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Walk initializes its GDI resources on creation of the first window.
	// The window stays hidden and has no model or audio device.
	window, err := walk.NewMainWindow()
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
	dir := os.Getenv("CAOLIS_VISUAL_QA")
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	cover := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			cover.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(255 - y), B: uint8((x + y) / 2), A: 255})
		}
	}
	track := domain.Track{ID: "fixture", Title: "Улыбнись (В моих лёгких выросли цветы 2025)", Artist: "Cupsize", Path: "fixture.mp3"}
	lines := make([]lyricLine, 30)
	for i := range lines {
		lines[i] = lyricLine{at: float64(i), text: fmt.Sprintf("Строка текста песни %d", i+1)}
	}
	for _, size := range [][2]int{{704, 400}, {1200, 720}} {
		for _, lang := range []string{"ru", "en"} {
			for _, page := range []string{"home", "search", "wave", "artist", "settings", "profile", "statistics", "diagnostics", "why", "full", "lyrics"} {
				v := view{page: page, lang: lang, theme: "dark-lime", current: track, hasCurrent: true, tracks: []domain.Track{track}, artist: track.Artist, artistSummary: "Описание исполнителя и найденные треки.", artistURL: "https://example.com", profile: "Listener", overlayPage: "search", lyricTitle: track.Title, lyricArtist: track.Artist, lyricSource: "LRCLIB", lyricLines: lines, lyricFollows: true, position: 12, duration: 269}
				if page == "lyrics" {
					v.overlayPage = "full"
				}
				v.infoLines = []string{"Listening statistics · 2026-12", "Artist · 12"}
				s := buildScene(v, size[0], size[1])
				for _, e := range s.items {
					if e.kind != "art" {
						continue
					}
					sz := min(1024, max(1, e.box.W))
					rad := min(sz/2, (e.radius*sz+e.box.W/2)/e.box.W)
					key := fmt.Sprintf("%s|%d|%d", e.text, sz, rad)
					if r.images[key] == nil {
						b, err := walk.NewBitmapFromImage(artwork.CoverImage(cover, sz, rad))
						if err != nil {
							t.Fatal(err)
						}
						r.images[key] = b
					}
				}
				bitmap, err := walk.NewBitmapForDPI(walk.Size{Width: size[0], Height: size[1]}, 96)
				if err != nil {
					t.Fatal(err)
				}
				canvas, err := walk.NewCanvasFromImage(bitmap)
				if err != nil {
					bitmap.Dispose()
					t.Fatal(err)
				}
				r.paint(canvas, s, walk.Rectangle{Width: size[0], Height: size[1]}, "", colorscheme.Colors(v.theme), v.levels, false, 0, "", v.position, v.duration)
				im, err := canvasImage(canvas)
				canvas.Dispose()
				bitmap.Dispose()
				if err != nil {
					t.Fatal(err)
				}
				var varied bool
				base := im.RGBAAt(0, 0)
				for y := 0; y < size[1] && !varied; y += 13 {
					for x := 0; x < size[0]; x += 13 {
						if im.RGBAAt(x, y) != base {
							varied = true
							break
						}
					}
				}
				if im.Bounds().Dx() != size[0] || im.Bounds().Dy() != size[1] || !varied {
					t.Fatalf("%s %s %v: empty or incorrectly sized render", page, lang, size)
				}
				if dir != "" {
					name := filepath.Join(dir, fmt.Sprintf("%s-%s-%dx%d.png", page, lang, size[0], size[1]))
					f, err := os.Create(name)
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, im)
					closeErr := f.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("write %s: %v, %v", name, err, closeErr)
					}
				}
			}
		}
	}
	// Exercise actual GDI scaling at common Windows display scales.
	for _, dpi := range []int{120, 144, 192} {
		for _, page := range []string{"home", "full", "lyrics"} {
			const width, height = 800, 560
			v := view{page: page, lang: "ru", theme: "dark-lime", current: track, hasCurrent: true, tracks: []domain.Track{track}, overlayPage: "home", lyricLines: lines, position: 12, duration: 269}
			s := buildScene(v, width, height)
			pixels := walk.Size{Width: width * dpi / 96, Height: height * dpi / 96}
			bitmap, err := walk.NewBitmapForDPI(pixels, dpi)
			if err != nil {
				t.Fatal(err)
			}
			canvas, err := walk.NewCanvasFromImage(bitmap)
			if err != nil {
				bitmap.Dispose()
				t.Fatal(err)
			}
			if canvas.DPI() != dpi {
				t.Errorf("canvas DPI %d, want %d", canvas.DPI(), dpi)
			}
			r.paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors(v.theme), v.levels, false, 0, "", v.position, v.duration)
			im, err := canvasImage(canvas)
			canvas.Dispose()
			bitmap.Dispose()
			if err != nil || im.Bounds().Dx() != pixels.Width || im.Bounds().Dy() != pixels.Height {
				t.Fatalf("%s at %d DPI: invalid bitmap: %v", page, dpi, err)
			}
			base := im.RGBAAt(5, 5)
			varied := false
			for y := 0; y < pixels.Height && !varied; y += 17 {
				for x := 0; x < pixels.Width; x += 17 {
					if im.RGBAAt(x, y) != base {
						varied = true
						break
					}
				}
			}
			corner := im.RGBAAt(pixels.Width-5, pixels.Height-5)
			if page == "lyrics" {
				corner = im.RGBAAt(5, pixels.Height-5)
			}
			if !varied || corner != base {
				t.Errorf("%s at %d DPI: scene was not rendered", page, dpi)
			}
		}
	}
	// Render intermediate animation frames using the same painter as the window.
	const frameWidth, frameHeight = 1200, 720
	v := view{page: "home", lang: "ru", theme: "dark-lime", current: track, hasCurrent: true, duration: 269}
	base := buildScene(v, frameWidth, frameHeight)
	v.page = "full"
	full := buildScene(v, frameWidth, frameHeight)
	under, player, ok := playerMorphScenes(base, full, 0.5)
	if !ok {
		t.Fatal("missing player transition")
	}
	v.page, v.overlayPage, v.lyricLines, v.lyricFollows = "lyrics", "full", lines, true
	drawer := buildScene(v, frameWidth, frameHeight)
	content, panel := drawerPaintScenes(drawer, drawer.drawerBounds.W/2, v)
	for name, layers := range map[string][]scene{"player-morph": {under, player}, "lyrics-slide": {content, panel}} {
		bitmap, err := walk.NewBitmapForDPI(walk.Size{Width: frameWidth, Height: frameHeight}, 96)
		if err != nil {
			t.Fatal(err)
		}
		canvas, err := walk.NewCanvasFromImage(bitmap)
		if err != nil {
			bitmap.Dispose()
			t.Fatal(err)
		}
		for _, layer := range layers {
			r.paint(canvas, layer, walk.Rectangle{}, "", colorscheme.Colors(v.theme), v.levels, false, 0, "", 0, v.duration)
		}
		im, err := canvasImage(canvas)
		canvas.Dispose()
		bitmap.Dispose()
		if err != nil {
			t.Fatal(err)
		}
		if dir != "" {
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, im)
			closeErr := f.Close()
			if err != nil || closeErr != nil {
				t.Fatalf("write transition frame: %v, %v", err, closeErr)
			}
		}
	}
	// Closing the renderer must cancel an in-flight artwork lookup without
	// posting a callback that could allocate GDI resources after shutdown.
	started := make(chan struct{})
	posted := make(chan func(), 1)
	r.find = func(string) (artData, bool) { return artData{title: "Pending"}, true }
	r.lookup = func(ctx context.Context, _, _, _ string) string {
		close(started)
		<-ctx.Done()
		return ""
	}
	r.post = func(f func()) { posted <- f }
	r.art("pending", 50, 5)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("artwork lookup did not start")
	}
	r.close()
	deadline := time.After(3 * time.Second)
	for len(r.workers) != 0 {
		select {
		case <-deadline:
			t.Fatal("artwork worker did not stop")
		case <-time.After(time.Millisecond):
		}
	}
	select {
	case <-posted:
		t.Fatal("artwork posted after renderer closed")
	default:
	}
}
