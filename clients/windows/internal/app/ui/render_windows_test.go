//go:build windows

package ui

import (
	lyrictext "github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/core/domain"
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
	r, err := NewRenderer(func(f func()) { f() }, func() {}, func(string) (ArtData, bool) { return ArtData{}, false })
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	dir := os.Getenv("CAOLIS_VISUAL_QA")
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	cover := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			// Original, synthetic cover for silent visual review.
			dx, dy := float64(x-112), float64(y-112)
			r := math.Hypot(dx, dy)
			light := math.Max(0, 1-r/210)
			ring := math.Pow((math.Sin(r*.27+dx*.012)+1)/2, 7)
			cover.SetNRGBA(x, y, color.NRGBA{
				R: uint8(17 + 45*light + 75*ring*light),
				G: uint8(23 + 65*light + 110*ring*light),
				B: uint8(18 + 30*light + 38*ring*light), A: 255,
			})
		}
	}
	track := domain.Track{ID: "fixture", Title: "Улыбнись (В моих лёгких выросли цветы 2025)", Artist: "Cupsize", Path: "fixture.mp3"}
	lines := make([]lyrictext.Line, 30)
	for i := range lines {
		lines[i] = lyrictext.Line{At: float64(i), Text: fmt.Sprintf("Строка текста песни %d", i+1)}
	}
	for _, size := range [][2]int{{300, 180}, {340, 184}, {500, 250}, {704, 400}, {1200, 720}} {
		for _, lang := range []string{"ru", "en"} {
			for _, page := range []string{"home", "search", "wave", "artist", "settings", "profile", "statistics", "diagnostics", "why", "full", "lyrics", "mini"} {
				if (page == "mini") != (size[0] <= 500) {
					continue
				}
				v := View{Page: page, Lang: lang, Theme: "dark-ink", Current: track, HasCurrent: true, Tracks: []domain.Track{track}, Artist: track.Artist, ArtistSummary: "Описание исполнителя и найденные треки.", ArtistURL: "https://example.com", Profile: "Listener", OverlayPage: "search", LyricTitle: track.Title, LyricArtist: track.Artist, LyricSource: "LRCLIB", LyricLines: lines, LyricFollows: true, Position: 12, Duration: 269}
				if page == "mini" {
					v.QuickActions = []string{"like", "queue", "open-app", "settings"}
				}
				if page == "lyrics" {
					v.OverlayPage = "full"
				}
				v.InfoLines = []string{"Listening statistics · 2026-12", "Artist · 12"}
				s := BuildScene(v, size[0], size[1])
				for _, e := range s.Items {
					if e.Kind != "art" {
						continue
					}
					sz := min(1024, max(1, e.Box.W))
					rad := min(sz/2, (e.radius*sz+e.Box.W/2)/e.Box.W)
					key := fmt.Sprintf("%s|%d|%d", e.Text, sz, rad)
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
				r.Paint(canvas, s, walk.Rectangle{Width: size[0], Height: size[1]}, "", colorscheme.Colors(v.Theme), v.Levels, false, 0, "", v.Position, v.Duration)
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
			v := View{Page: page, Lang: "ru", Theme: "dark-lime", Current: track, HasCurrent: true, Tracks: []domain.Track{track}, OverlayPage: "home", LyricLines: lines, Position: 12, Duration: 269}
			s := BuildScene(v, width, height)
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
			r.Paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors(v.Theme), v.Levels, false, 0, "", v.Position, v.Duration)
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
			palette := colorscheme.Colors(v.Theme)
			expected := palette["bg"]
			if !varied || corner.R != expected.R() || corner.G != expected.G() || corner.B != expected.B() {
				t.Errorf("%s at %d DPI: scene was not rendered", page, dpi)
			}
		}
	}
	// Render intermediate animation frames using the same painter as the window.
	const frameWidth, frameHeight = 1200, 720
	v := View{Page: "home", Lang: "ru", Theme: "dark-lime", Current: track, HasCurrent: true, Duration: 269}
	base := BuildScene(v, frameWidth, frameHeight)
	v.Page = "full"
	full := BuildScene(v, frameWidth, frameHeight)
	under, player, ok := PlayerMorphScenes(base, full, 0.5)
	if !ok {
		t.Fatal("missing player transition")
	}
	v.Page, v.OverlayPage, v.LyricLines, v.LyricFollows = "lyrics", "full", lines, true
	drawer := BuildScene(v, frameWidth, frameHeight)
	content, panel := DrawerPaintScenes(drawer, drawer.DrawerBounds.W/2, v)
	for name, layers := range map[string][]Scene{"player-morph": {under, player}, "lyrics-slide": {content, panel}} {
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
			r.Paint(canvas, layer, walk.Rectangle{}, "", colorscheme.Colors(v.Theme), v.Levels, false, 0, "", 0, v.Duration)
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
	r.find = func(string) (ArtData, bool) { return ArtData{Title: "Pending"}, true }
	r.Lookup = func(ctx context.Context, _, _, _ string) string {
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
	r.Close()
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
