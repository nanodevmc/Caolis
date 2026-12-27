//go:build windows

package ui

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"image"
	"image/color"
	imagedraw "image/draw"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/windows/internal/app/artwork"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
	"github.com/nanodevmc/caolis/windows/internal/app/wave"
)

//go:embed assets/MaterialIcons-Regular.ttf assets/MaterialIcons-Regular.codepoints assets/caolis.ico assets/caolis.png
var Assets embed.FS

type Palette = colorscheme.Palette

var gdi = syscall.NewLazyDLL("gdi32.dll")
var addFont = gdi.NewProc("AddFontResourceExW")
var removeFont = gdi.NewProc("RemoveFontResourceExW")

type Renderer struct {
	brushes    map[walk.Color]*walk.SolidColorBrush
	fonts      map[string]*walk.Font
	Icons      map[string]rune
	Logo       *walk.Bitmap
	scrim      *walk.Bitmap
	images     map[string]*walk.Bitmap
	artUsage   artwork.Usage
	waveLevels [64]float64
	waveTime   time.Time
	waveClock  func() time.Time
	buttons    map[string]*walk.Bitmap
	pending    map[string]bool
	failed     map[string]time.Time
	qr         *walk.Bitmap
	qrPayload  string
	qrModules  int
	FontPath   string
	post       func(func())
	changed    func()
	find       func(string) (ArtData, bool)
	Lookup     func(context.Context, string, string, string) string
	workers    chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc
	closed     bool // accessed only on the UI thread
}
type ArtData struct {
	Data                                      []byte
	Path, Embedded, Url, Title, Artist, Album string
}

func NewRenderer(post func(func()), changed func(), find func(string) (ArtData, bool)) (*Renderer, error) {
	r := &Renderer{brushes: map[walk.Color]*walk.SolidColorBrush{}, fonts: map[string]*walk.Font{}, Icons: map[string]rune{}, images: map[string]*walk.Bitmap{}, buttons: map[string]*walk.Bitmap{}, pending: map[string]bool{}, failed: map[string]time.Time{}, post: post, changed: changed, find: find, workers: make(chan struct{}, 2)}
	data, _ := Assets.ReadFile("assets/MaterialIcons-Regular.codepoints")
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 {
			n, err := strconv.ParseInt(fields[1], 16, 32)
			if err == nil {
				r.Icons[fields[0]] = rune(n)
			}
		}
	}
	dir, err := os.MkdirTemp("", "caolis-font-")
	if err != nil {
		return nil, err
	}
	r.FontPath = filepath.Join(dir, "MaterialIcons-Regular.ttf")
	data, _ = Assets.ReadFile("assets/MaterialIcons-Regular.ttf")
	if err = os.WriteFile(r.FontPath, data, 0600); err != nil {
		_ = os.Remove(dir)
		return nil, err
	}
	p, _ := syscall.UTF16PtrFromString(r.FontPath)
	n, _, e := addFont.Call(uintptr(unsafe.Pointer(p)), 0x10, 0)
	if n == 0 {
		_ = os.Remove(r.FontPath)
		_ = os.Remove(dir)
		return nil, fmt.Errorf("load Material Icons: %v", e)
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	data, _ = Assets.ReadFile("assets/caolis.png")
	if im, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		r.Logo, _ = walk.NewBitmapFromImage(im)
	}
	dark := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dark.SetRGBA(0, 0, color.RGBA{A: 255})
	r.scrim, _ = walk.NewBitmapFromImage(dark)
	return r, nil
}

func (r *Renderer) Close() {
	if r.closed {
		return
	}
	r.closed = true
	if r.cancel != nil {
		r.cancel()
	}
	for _, f := range r.fonts {
		f.Dispose()
	}
	for _, b := range r.brushes {
		b.Dispose()
	}
	for _, b := range r.images {
		b.Dispose()
	}
	for _, b := range r.buttons {
		b.Dispose()
	}
	if r.Logo != nil {
		r.Logo.Dispose()
	}
	if r.scrim != nil {
		r.scrim.Dispose()
	}
	if r.qr != nil {
		r.qr.Dispose()
	}
	if r.FontPath != "" {
		p, _ := syscall.UTF16PtrFromString(r.FontPath)
		removeFont.Call(uintptr(unsafe.Pointer(p)), 0x10, 0)
		_ = os.Remove(r.FontPath)
		_ = os.Remove(filepath.Dir(r.FontPath))
	}
}

func (r *Renderer) brush(c walk.Color) *walk.SolidColorBrush {
	if b := r.brushes[c]; b != nil {
		return b
	}
	b, _ := walk.NewSolidColorBrush(c)
	r.brushes[c] = b
	return b
}
func (r *Renderer) Font(size int, bold, icon bool) *walk.Font {
	key := fmt.Sprintf("%d/%t/%t", size, bold, icon)
	if f := r.fonts[key]; f != nil {
		return f
	}
	family := "Segoe UI"
	style := walk.FontStyle(0)
	if bold && size >= 22 && !icon {
		family = "Segoe UI Semibold"
	} else if bold {
		style = walk.FontBold
	}
	if icon {
		family = "Material Icons"
	}
	f, _ := walk.NewFont(family, max(7, int(float64(size)*0.75+0.5)), style)
	r.fonts[key] = f
	return f
}
func Wr(b Rect) walk.Rectangle { return walk.Rectangle{X: b.X, Y: b.Y, Width: b.W, Height: b.H} }
func (r *Renderer) Fill(c *walk.Canvas, b Rect, color walk.Color, rad int) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	br := r.brush(color)
	if br == nil {
		return
	}
	rad = min(rad, min(b.W, b.H)/2)
	if rad > 0 {
		_ = c.FillRoundedRectangle(br, Wr(b), walk.Size{Width: rad * 2, Height: rad * 2})
	} else {
		_ = c.FillRectangle(br, Wr(b))
	}
}

// Cache antialiased button backgrounds at the current display DPI.
func (r *Renderer) roundButton(c *walk.Canvas, b Rect, fill walk.Color, radius int) bool {
	if b.W <= 0 || b.H <= 0 || radius < 6 {
		return false
	}
	dpi := max(96, c.DPI())
	w, h := max(1, (b.W*dpi+95)/96), max(1, (b.H*dpi+95)/96)
	rad := min((radius*dpi+95)/96, min(w, h)/2)
	key := fmt.Sprintf("%d/%d/%d/%d", w, h, rad, fill)
	bmp := r.buttons[key]
	if bmp == nil {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		imagedraw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: fill.R(), G: fill.G(), B: fill.B(), A: 255}), image.Point{}, imagedraw.Src)
		artwork.RoundAlpha(img, rad)
		var err error
		bmp, err = walk.NewBitmapFromImageForDPI(img, dpi)
		if err != nil {
			return false
		}
		if len(r.buttons) >= 128 {
			for oldKey, old := range r.buttons {
				old.Dispose()
				delete(r.buttons, oldKey)
				break
			}
		}
		r.buttons[key] = bmp
	}
	return c.DrawImageStretched(bmp, Wr(b)) == nil
}

// Prepare the bitmap before opening the QR page so a rendering failure can
// be reported to the user. GDI objects stay on the UI thread.
func (r *Renderer) PrepareProfileQR(payload string) error {
	if payload == "" {
		return fmt.Errorf("empty profile QR payload")
	}
	if r.qr != nil && r.qrPayload == payload {
		return nil
	}
	code, err := qrcode.New(payload, qrcode.Medium)
	if err != nil {
		return err
	}
	modules := len(code.Bitmap())
	bitmap, err := walk.NewBitmapFromImage(code.Image(-8))
	if err != nil {
		return err
	}
	if r.qr != nil {
		r.qr.Dispose()
	}
	r.qr, r.qrPayload, r.qrModules = bitmap, payload, modules
	return nil
}

func (r *Renderer) Paint(c *walk.Canvas, s Scene, update walk.Rectangle, hover string, p Palette, levels [64]float64, playing bool, phase float64, qr string, position, duration float64) {
	var displayLevels [64]float64
	if playing {
		now := time.Now()
		if r.waveClock != nil {
			now = r.waveClock()
		}
		if r.waveTime.IsZero() || now.Sub(r.waveTime) >= 16*time.Millisecond {
			elapsed := now.Sub(r.waveTime)
			if r.waveTime.IsZero() {
				elapsed = 16 * time.Millisecond
			}
			r.waveLevels = wave.Smooth(r.waveLevels, wave.DisplayLevels(levels), elapsed)
			r.waveTime = now
		}
		displayLevels = r.waveLevels
	} else {
		r.waveTime = time.Time{}
		r.waveLevels = [64]float64{}
	}
	var clip Rect
	var savedDC int32
	defer func() {
		if savedDC != 0 {
			win.RestoreDC(c.HDC(), savedDC)
		}
	}()
	for _, e := range s.Items {
		if e.clip != clip {
			if savedDC != 0 {
				win.RestoreDC(c.HDC(), savedDC)
				savedDC = 0
			}
			clip = e.clip
			if clip != (Rect{}) {
				savedDC = win.SaveDC(c.HDC())
				if savedDC != 0 {
					b := walk.RectangleFrom96DPI(Wr(clip), c.DPI())
					win.IntersectClipRect(c.HDC(), int32(b.X), int32(b.Y), int32(b.X+b.Width), int32(b.Y+b.Height))
				}
			}
		}
		if update.Width > 0 && update.Height > 0 && (e.Box.X >= update.X+update.Width || e.Box.Y >= update.Y+update.Height || e.Box.X+e.Box.W <= update.X || e.Box.Y+e.Box.H <= update.Y) {
			continue
		}
		paintColor := func(key string) walk.Color {
			c := p[key]
			if e.Action == hover && strings.HasPrefix(e.Action, "lyric-seek:") {
				c = p["accent"]
			}
			if e.fade > 0 && e.fadeBg != "" {
				c = colorscheme.Mix(p[e.fadeBg], c, 1-e.fade)
			}
			return c
		}
		switch e.Kind {
		case "time":
			value := position
			if e.Text == "duration" {
				value = duration
			}
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextNoPrefix
			if e.center {
				flags |= walk.TextCenter
			}
			_ = c.DrawText(clockText(value), r.Font(e.size, false, false), paintColor(e.color), Wr(e.Box), flags)
		case "seekbar":
			b := e.Box
			x := b.X + SeekPixel(position, duration, b.W)
			r.Fill(c, Rect{b.X, b.Y + b.H/2 - 2, b.W, 4}, p["surface3"], 2)
			r.Fill(c, Rect{b.X, b.Y + b.H/2 - 2, x - b.X, 4}, p["accent"], 2)
			r.Fill(c, Rect{x - 5, b.Y + b.H/2 - 5, 10, 10}, p["accent"], 5)
		case "slider":
			b := e.Box
			x := b.X + int(float64(b.W)*s.Volume)
			r.Fill(c, Rect{b.X, b.Y + b.H/2 - 2, b.W, 4}, p["surface3"], 2)
			r.Fill(c, Rect{b.X, b.Y + b.H/2 - 2, x - b.X, 4}, p["accent"], 2)
			r.Fill(c, Rect{x - 5, b.Y + b.H/2 - 5, 10, 10}, p["accent"], 5)
		case "scrim":
			if r.scrim != nil {
				_ = c.DrawBitmapWithOpacity(r.scrim, Wr(e.Box), 150)
			}
		case "row":
			bg := p[e.background]
			if e.Text == "current" || (e.Action != "" && e.Action == hover) {
				bg = p["surface3"]
			}
			r.Fill(c, e.Box, bg, e.radius)
		case "panel", "button":
			if e.Kind != "button" || e.fade > 0 || !r.roundButton(c, e.Box, p[e.background], e.radius) {
				r.Fill(c, e.Box, paintColor(e.background), e.radius)
			}
			if e.Kind == "button" && e.Text != "" {
				b := e.Box
				if e.hasIcon {
					b.X += 38
					b.W -= 42
				}
				_ = c.DrawText(e.Text, r.Font(e.size, false, false), paintColor(e.color), Wr(b), walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis|walk.TextNoPrefix|walk.TextCenter)
			}
		case "text":
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextEndEllipsis | walk.TextNoPrefix
			if e.wrap {
				flags = walk.TextWordbreak | walk.TextWordEllipsis | walk.TextNoPrefix
			}
			if e.center {
				flags |= walk.TextCenter
			}
			_ = c.DrawText(e.Text, r.Font(e.size, e.bold, false), paintColor(e.color), Wr(e.Box), flags)
		case "lyric-line":
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextEndEllipsis | walk.TextNoPrefix
			font := r.Font(e.size, false, false)
			_ = c.DrawText(e.Text, font, paintColor(e.color), Wr(e.Box), flags)
			if step := LyricVisualStep(e, position); step > 0 {
				_ = c.DrawText(lyrictext.Prefix(e.Text, step), font, p["accent"], Wr(e.Box), flags)
			}
		case "icon":
			if glyph, ok := r.Icons[e.Text]; ok {
				_ = c.DrawText(string(glyph), r.Font(e.size, false, true), paintColor(e.color), Wr(e.Box), walk.TextVCenter|walk.TextSingleLine|walk.TextCenter|walk.TextNoPrefix)
			}
		case "logo":
			if r.Logo != nil {
				_ = c.DrawImageStretched(r.Logo, Wr(e.Box))
			}
		case "art":
			r.Fill(c, e.Box, p[e.background], e.radius)
			dpi := max(96, c.DPI())
			size := min(1024, max(1, (e.Box.W*dpi+95)/96))
			radius := min(size/2, (e.radius*size+e.Box.W/2)/e.Box.W)
			if b := r.art(e.Text, size, radius); b != nil {
				_ = c.DrawImageStretched(b, Wr(e.Box))
			} else if glyph, ok := r.Icons["graphic_eq"]; ok {
				sz := min(42, e.Box.W/2)
				b := Rect{e.Box.X + (e.Box.W-sz)/2, e.Box.Y + (e.Box.H-sz)/2, sz, sz}
				_ = c.DrawText(string(glyph), r.Font(sz, false, true), p["accent"], Wr(b), walk.TextVCenter|walk.TextCenter|walk.TextSingleLine)
			}
		case "ambient":
			// A small, quiet motion signature in the toolbar.
			const bars = 24
			step := float64(e.Box.W) / bars
			for i := 0; i < bars; i++ {
				t := float64(i) / float64(bars-1)
				envelope := math.Sin(t * math.Pi)
				amp := 0.25 + 0.75*envelope*math.Abs(math.Sin(t*8+phase))
				height := max(2, int(float64(e.Box.H)*amp))
				r.Fill(c, Rect{e.Box.X + int(float64(i)*step), e.Box.Y + (e.Box.H-height)/2, max(1, int(step*0.45)), height}, paintColor(e.color), 1)
			}
		case "wave":
			count := min(64, max(12, e.Box.W/9))
			step := float64(e.Box.W) / float64(count)
			for i := 0; i < count; i++ {
				f := float64(i) / float64(count)
				amp := 0.15 + 0.7*math.Abs(math.Sin(f*math.Pi*3+phase))
				if e.Text == "player" && !playing {
					amp = 0.16
				}
				if playing {
					amp = wave.FastAmplitude(displayLevels[i*64/count])
				}
				h := max(3, int(float64(e.Box.H)*amp))
				x := e.Box.X + int(float64(i)*step)
				r.Fill(c, Rect{x, e.Box.Y + (e.Box.H-h)/2, max(2, int(step*0.49)), h}, paintColor(e.color), 2)
			}
		case "qr":
			r.Fill(c, e.Box, colorscheme.Hex(0xffffff), 0)
			if r.qr != nil && qr != "" && r.qrPayload == qr {
				// Keep every module the same integer width, including the quiet
				// zone provided by the encoder. Avoid fractional resampling.
				n := max(1, r.qrModules)
				scale := max(1, min(e.Box.W, e.Box.H)/n)
				size := n * scale
				b := Rect{e.Box.X + (e.Box.W-size)/2, e.Box.Y + (e.Box.H-size)/2, size, size}
				_ = c.DrawImageStretched(r.qr, Wr(b))
			} else if e.Text != "" {
				_ = c.DrawText(e.Text, r.Font(15, false, false), colorscheme.Hex(0x252525), Wr(e.Box.Inset(16)), walk.TextVCenter|walk.TextCenter|walk.TextWordbreak|walk.TextNoPrefix)
			}
		}
	}
}

// All GDI objects are created and disposed on the UI thread.
func (r *Renderer) art(id string, size, radius int) *walk.Bitmap {
	if r.closed {
		return nil
	}
	key := fmt.Sprintf("%s|%d|%d", id, size, radius)
	if b := r.images[key]; b != nil {
		r.artUsage.Touch(key)
		return b
	}
	if r.pending[key] || len(r.pending) >= 256 {
		return nil
	}
	if at, ok := r.failed[key]; ok && time.Since(at) < time.Minute {
		return nil
	}
	a, ok := r.find(id)
	if !ok {
		return nil
	}
	r.pending[key] = true
	lookup := r.Lookup
	go func() {
		select {
		case r.workers <- struct{}{}:
		case <-r.ctx.Done():
			return
		}
		defer func() { <-r.workers }()
		ctx, cancel := context.WithTimeout(r.ctx, 12*time.Second)
		defer cancel()
		data := a.Data
		if len(data) == 0 && a.Embedded != "" {
			data, _ = library.ReadEmbeddedArtwork(a.Embedded)
		}
		if len(data) == 0 && a.Path != "" {
			if f, err := os.Open(a.Path); err == nil {
				data, _ = artwork.Read(f)
				_ = f.Close()
			}
		}
		if len(data) == 0 && a.Url == "" && a.Title != "" && lookup != nil {
			a.Url = lookup(ctx, a.Title, a.Artist, a.Album)
		}
		if len(data) == 0 && a.Url != "" {
			data = fetchArtwork(ctx, a.Url)
		}
		var img image.Image
		if ctx.Err() == nil {
			img = artwork.Decode(data)
		}
		// Old library entries and embedded tags may contain only thumbnails.
		// Upgrade the full player when a matching online cover is available.
		if img != nil && size >= 300 && min(img.Bounds().Dx(), img.Bounds().Dy()) < size && lookup != nil && a.Title != "" && a.Artist != "" {
			if address := lookup(ctx, a.Title, a.Artist, a.Album); address != "" && address != a.Url {
				if better := artwork.Decode(fetchArtwork(ctx, address)); better != nil &&
					min(better.Bounds().Dx(), better.Bounds().Dy()) > min(img.Bounds().Dx(), img.Bounds().Dy()) {
					img = better
				}
			}
		}
		if img != nil {
			img = artwork.CoverImage(img, size, radius)
		}
		if r.ctx.Err() != nil {
			return
		}
		r.post(func() {
			if r.closed {
				return
			}
			delete(r.pending, key)
			if img == nil {
				r.markFailed(key)
				return
			}
			b, err := walk.NewBitmapFromImage(img)
			if err != nil {
				r.markFailed(key)
				return
			}
			if len(r.images) >= 128 {
				oldKey := r.artUsage.Oldest()
				if oldKey == "" {
					for k := range r.images {
						oldKey = k
						break
					}
				}
				if old := r.images[oldKey]; old != nil {
					old.Dispose()
				}
				delete(r.images, oldKey)
				r.artUsage.Remove(oldKey)
			}
			r.images[key] = b
			r.artUsage.Touch(key)
			r.changed()
		})
	}()
	return nil
}

func fetchArtwork(ctx context.Context, address string) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil
	}
	resp, err := netcache.NewClient(12 * time.Second).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	data, _ := artwork.Read(resp.Body)
	return data
}

func (r *Renderer) markFailed(key string) {
	if len(r.failed) >= 256 {
		for old := range r.failed {
			delete(r.failed, old)
			break
		}
	}
	r.failed[key] = time.Now()
}
