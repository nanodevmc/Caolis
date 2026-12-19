//go:build windows

package main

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
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/netcache"
	qrcode "github.com/skip2/go-qrcode"
)

//go:embed assets/MaterialIcons-Regular.ttf assets/MaterialIcons-Regular.codepoints assets/caolis.ico assets/caolis.png
var assets embed.FS

type palette map[string]walk.Color

func hexColor(n uint32) walk.Color { return walk.RGB(byte(n>>16), byte(n>>8), byte(n)) }
func colors(theme string) palette {
	accent, on := uint32(0xc9f276), uint32(0x17220b)
	switch theme {
	case "dark-ocean":
		accent = 0x9bd3f5
		on = 0x10232e
	case "dark-violet":
		accent = 0xd0bcff
		on = 0x241742
	case "dark-amber":
		accent = 0xffc779
		on = 0x30200c
	}
	m := map[string]uint32{"bg": 0x11140f, "surface": 0x191d17, "surface2": 0x22271e, "surface3": 0x30372b, "hero": 0x262e20, "selected": 0x303b22, "text": 0xe9eee3, "muted": 0xa5ad9d, "accent": accent, "onAccent": on}
	p := palette{}
	for k, v := range m {
		p[k] = hexColor(v)
	}
	p["lyric-near"] = mixColor(p["surface"], p["text"], 0.72)
	p["lyric-mid"] = mixColor(p["surface"], p["text"], 0.56)
	p["lyric-far"] = mixColor(p["surface"], p["text"], 0.42)
	return p
}

func mixColor(background, foreground walk.Color, amount float64) walk.Color {
	channel := func(a, b byte) byte { return byte(float64(a) + (float64(b)-float64(a))*amount + 0.5) }
	return walk.RGB(channel(background.R(), foreground.R()), channel(background.G(), foreground.G()), channel(background.B(), foreground.B()))
}

var gdi = syscall.NewLazyDLL("gdi32.dll")
var addFont = gdi.NewProc("AddFontResourceExW")
var removeFont = gdi.NewProc("RemoveFontResourceExW")

type renderer struct {
	brushes    map[walk.Color]*walk.SolidColorBrush
	fonts      map[string]*walk.Font
	icons      map[string]rune
	logo       *walk.Bitmap
	scrim      *walk.Bitmap
	images     map[string]*walk.Bitmap
	artUsage   artworkUsage
	waveLevels [64]float64
	waveTime   time.Time
	waveClock  func() time.Time
	buttons    map[string]*walk.Bitmap
	pending    map[string]bool
	failed     map[string]time.Time
	qr         *walk.Bitmap
	qrPayload  string
	fontPath   string
	post       func(func())
	changed    func()
	find       func(string) (artData, bool)
	lookup     func(context.Context, string, string, string) string
	workers    chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc
	closed     bool // accessed only on the UI thread
}
type artData struct {
	data                                      []byte
	path, embedded, url, title, artist, album string
}

func newRenderer(post func(func()), changed func(), find func(string) (artData, bool)) (*renderer, error) {
	r := &renderer{brushes: map[walk.Color]*walk.SolidColorBrush{}, fonts: map[string]*walk.Font{}, icons: map[string]rune{}, images: map[string]*walk.Bitmap{}, buttons: map[string]*walk.Bitmap{}, pending: map[string]bool{}, failed: map[string]time.Time{}, post: post, changed: changed, find: find, workers: make(chan struct{}, 2)}
	data, _ := assets.ReadFile("assets/MaterialIcons-Regular.codepoints")
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 {
			n, err := strconv.ParseInt(fields[1], 16, 32)
			if err == nil {
				r.icons[fields[0]] = rune(n)
			}
		}
	}
	dir, err := os.MkdirTemp("", "caolis-font-")
	if err != nil {
		return nil, err
	}
	r.fontPath = filepath.Join(dir, "MaterialIcons-Regular.ttf")
	data, _ = assets.ReadFile("assets/MaterialIcons-Regular.ttf")
	if err = os.WriteFile(r.fontPath, data, 0600); err != nil {
		_ = os.Remove(dir)
		return nil, err
	}
	p, _ := syscall.UTF16PtrFromString(r.fontPath)
	n, _, e := addFont.Call(uintptr(unsafe.Pointer(p)), 0x10, 0)
	if n == 0 {
		_ = os.Remove(r.fontPath)
		_ = os.Remove(dir)
		return nil, fmt.Errorf("load Material Icons: %v", e)
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	data, _ = assets.ReadFile("assets/caolis.png")
	if im, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		r.logo, _ = walk.NewBitmapFromImage(im)
	}
	dark := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dark.SetRGBA(0, 0, color.RGBA{A: 255})
	r.scrim, _ = walk.NewBitmapFromImage(dark)
	return r, nil
}

func (r *renderer) close() {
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
	if r.logo != nil {
		r.logo.Dispose()
	}
	if r.scrim != nil {
		r.scrim.Dispose()
	}
	if r.qr != nil {
		r.qr.Dispose()
	}
	if r.fontPath != "" {
		p, _ := syscall.UTF16PtrFromString(r.fontPath)
		removeFont.Call(uintptr(unsafe.Pointer(p)), 0x10, 0)
		_ = os.Remove(r.fontPath)
		_ = os.Remove(filepath.Dir(r.fontPath))
	}
}

func (r *renderer) brush(c walk.Color) *walk.SolidColorBrush {
	if b := r.brushes[c]; b != nil {
		return b
	}
	b, _ := walk.NewSolidColorBrush(c)
	r.brushes[c] = b
	return b
}
func (r *renderer) font(size int, bold, icon bool) *walk.Font {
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
func wr(b rect) walk.Rectangle { return walk.Rectangle{X: b.X, Y: b.Y, Width: b.W, Height: b.H} }
func (r *renderer) fill(c *walk.Canvas, b rect, color walk.Color, rad int) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	br := r.brush(color)
	if br == nil {
		return
	}
	rad = min(rad, min(b.W, b.H)/2)
	if rad > 0 {
		_ = c.FillRoundedRectangle(br, wr(b), walk.Size{Width: rad * 2, Height: rad * 2})
	} else {
		_ = c.FillRectangle(br, wr(b))
	}
}

// Cache antialiased button backgrounds at the current display DPI.
func (r *renderer) roundButton(c *walk.Canvas, b rect, fill walk.Color, radius int) bool {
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
		roundAlpha(img, rad)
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
	return c.DrawImageStretched(bmp, wr(b)) == nil
}

// Prepare the bitmap before opening the QR page so a rendering failure can
// be reported to the user. GDI objects stay on the UI thread.
func (r *renderer) prepareProfileQR(payload string) error {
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
	bitmap, err := walk.NewBitmapFromImage(code.Image(1024))
	if err != nil {
		return err
	}
	if r.qr != nil {
		r.qr.Dispose()
	}
	r.qr, r.qrPayload = bitmap, payload
	return nil
}

func (r *renderer) paint(c *walk.Canvas, s scene, update walk.Rectangle, hover string, p palette, levels [64]float64, playing bool, phase float64, qr string, position, duration float64) {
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
			r.waveLevels = smoothWave(r.waveLevels, waveDisplayLevels(levels), elapsed)
			r.waveTime = now
		}
		displayLevels = r.waveLevels
	} else {
		r.waveTime = time.Time{}
		r.waveLevels = [64]float64{}
	}
	var clip rect
	var savedDC int32
	defer func() {
		if savedDC != 0 {
			win.RestoreDC(c.HDC(), savedDC)
		}
	}()
	for _, e := range s.items {
		if e.clip != clip {
			if savedDC != 0 {
				win.RestoreDC(c.HDC(), savedDC)
				savedDC = 0
			}
			clip = e.clip
			if clip != (rect{}) {
				savedDC = win.SaveDC(c.HDC())
				if savedDC != 0 {
					b := walk.RectangleFrom96DPI(wr(clip), c.DPI())
					win.IntersectClipRect(c.HDC(), int32(b.X), int32(b.Y), int32(b.X+b.Width), int32(b.Y+b.Height))
				}
			}
		}
		if update.Width > 0 && update.Height > 0 && (e.box.X >= update.X+update.Width || e.box.Y >= update.Y+update.Height || e.box.X+e.box.W <= update.X || e.box.Y+e.box.H <= update.Y) {
			continue
		}
		paintColor := func(key string) walk.Color {
			c := p[key]
			if e.action == hover && strings.HasPrefix(e.action, "lyric-seek:") {
				c = p["accent"]
			}
			if e.fade > 0 && e.fadeBg != "" {
				c = mixColor(p[e.fadeBg], c, 1-e.fade)
			}
			return c
		}
		switch e.kind {
		case "time":
			value := position
			if e.text == "duration" {
				value = duration
			}
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextNoPrefix
			if e.center {
				flags |= walk.TextCenter
			}
			_ = c.DrawText(clockText(value), r.font(e.size, false, false), paintColor(e.color), wr(e.box), flags)
		case "seekbar":
			b := e.box
			x := b.X + seekPixel(position, duration, b.W)
			r.fill(c, rect{b.X, b.Y + b.H/2 - 2, b.W, 4}, p["surface3"], 2)
			r.fill(c, rect{b.X, b.Y + b.H/2 - 2, x - b.X, 4}, p["accent"], 2)
			r.fill(c, rect{x - 5, b.Y + b.H/2 - 5, 10, 10}, p["accent"], 5)
		case "slider":
			b := e.box
			x := b.X + int(float64(b.W)*s.volume)
			r.fill(c, rect{b.X, b.Y + b.H/2 - 2, b.W, 4}, p["surface3"], 2)
			r.fill(c, rect{b.X, b.Y + b.H/2 - 2, x - b.X, 4}, p["accent"], 2)
			r.fill(c, rect{x - 5, b.Y + b.H/2 - 5, 10, 10}, p["accent"], 5)
		case "scrim":
			if r.scrim != nil {
				_ = c.DrawBitmapWithOpacity(r.scrim, wr(e.box), 150)
			}
		case "row":
			bg := p[e.background]
			if e.text == "current" || (e.action != "" && e.action == hover) {
				bg = p["surface3"]
			}
			r.fill(c, e.box, bg, e.radius)
		case "panel", "button":
			if e.kind != "button" || e.fade > 0 || !r.roundButton(c, e.box, p[e.background], e.radius) {
				r.fill(c, e.box, paintColor(e.background), e.radius)
			}
			if e.kind == "button" && e.text != "" {
				b := e.box
				if e.hasIcon {
					b.X += 38
					b.W -= 42
				}
				_ = c.DrawText(e.text, r.font(e.size, false, false), paintColor(e.color), wr(b), walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis|walk.TextNoPrefix|walk.TextCenter)
			}
		case "text":
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextEndEllipsis | walk.TextNoPrefix
			if e.wrap {
				flags = walk.TextWordbreak | walk.TextWordEllipsis | walk.TextNoPrefix
			}
			if e.center {
				flags |= walk.TextCenter
			}
			_ = c.DrawText(e.text, r.font(e.size, e.bold, false), paintColor(e.color), wr(e.box), flags)
		case "lyric-line":
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextEndEllipsis | walk.TextNoPrefix
			font := r.font(e.size, false, false)
			_ = c.DrawText(e.text, font, paintColor(e.color), wr(e.box), flags)
			if step := lyricVisualStep(e, position); step > 0 {
				_ = c.DrawText(lyricPrefix(e.text, step), font, p["accent"], wr(e.box), flags)
			}
		case "icon":
			if glyph, ok := r.icons[e.text]; ok {
				_ = c.DrawText(string(glyph), r.font(e.size, false, true), paintColor(e.color), wr(e.box), walk.TextVCenter|walk.TextSingleLine|walk.TextCenter|walk.TextNoPrefix)
			}
		case "logo":
			if r.logo != nil {
				_ = c.DrawImageStretched(r.logo, wr(e.box))
			}
		case "art":
			r.fill(c, e.box, p[e.background], e.radius)
			dpi := max(96, c.DPI())
			size := min(1024, max(1, (e.box.W*dpi+95)/96))
			radius := min(size/2, (e.radius*size+e.box.W/2)/e.box.W)
			if b := r.art(e.text, size, radius); b != nil {
				_ = c.DrawImageStretched(b, wr(e.box))
			} else if glyph, ok := r.icons["graphic_eq"]; ok {
				sz := min(42, e.box.W/2)
				b := rect{e.box.X + (e.box.W-sz)/2, e.box.Y + (e.box.H-sz)/2, sz, sz}
				_ = c.DrawText(string(glyph), r.font(sz, false, true), p["accent"], wr(b), walk.TextVCenter|walk.TextCenter|walk.TextSingleLine)
			}
		case "wave":
			count := min(64, max(12, e.box.W/9))
			step := float64(e.box.W) / float64(count)
			for i := 0; i < count; i++ {
				f := float64(i) / float64(count)
				amp := 0.15 + 0.7*math.Abs(math.Sin(f*math.Pi*3+phase))
				if e.text == "player" && !playing {
					amp = 0.16
				}
				if playing {
					amp = fastWaveAmplitude(displayLevels[i*64/count])
				}
				h := max(3, int(float64(e.box.H)*amp))
				x := e.box.X + int(float64(i)*step)
				r.fill(c, rect{x, e.box.Y + (e.box.H-h)/2, max(2, int(step*0.49)), h}, paintColor(e.color), 2)
			}
		case "qr":
			r.fill(c, e.box, hexColor(0xffffff), 8)
			if r.qr != nil && qr != "" && r.qrPayload == qr {
				_ = c.DrawImageStretched(r.qr, wr(e.box.inset(12)))
			} else if e.text != "" {
				_ = c.DrawText(e.text, r.font(15, false, false), hexColor(0x252525), wr(e.box.inset(16)), walk.TextVCenter|walk.TextCenter|walk.TextWordbreak|walk.TextNoPrefix)
			}
		}
	}
}

// All GDI objects are created and disposed on the UI thread.
func (r *renderer) art(id string, size, radius int) *walk.Bitmap {
	if r.closed {
		return nil
	}
	key := fmt.Sprintf("%s|%d|%d", id, size, radius)
	if b := r.images[key]; b != nil {
		r.artUsage.touch(key)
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
	lookup := r.lookup
	go func() {
		select {
		case r.workers <- struct{}{}:
		case <-r.ctx.Done():
			return
		}
		defer func() { <-r.workers }()
		ctx, cancel := context.WithTimeout(r.ctx, 12*time.Second)
		defer cancel()
		data := a.data
		if len(data) == 0 && a.embedded != "" {
			data, _ = library.ReadEmbeddedArtwork(a.embedded)
		}
		if len(data) == 0 && a.path != "" {
			if f, err := os.Open(a.path); err == nil {
				data, _ = readArtwork(f)
				_ = f.Close()
			}
		}
		if len(data) == 0 && a.url == "" && a.title != "" && lookup != nil {
			a.url = lookup(ctx, a.title, a.artist, a.album)
		}
		if len(data) == 0 && a.url != "" {
			data = fetchArtwork(ctx, a.url)
		}
		var img image.Image
		if ctx.Err() == nil {
			img = decodeArtwork(data)
		}
		// Old library entries and embedded tags may contain only thumbnails.
		// Upgrade the full player when a matching online cover is available.
		if img != nil && size >= 300 && min(img.Bounds().Dx(), img.Bounds().Dy()) < size && lookup != nil && a.title != "" && a.artist != "" {
			if address := lookup(ctx, a.title, a.artist, a.album); address != "" && address != a.url {
				if better := decodeArtwork(fetchArtwork(ctx, address)); better != nil &&
					min(better.Bounds().Dx(), better.Bounds().Dy()) > min(img.Bounds().Dx(), img.Bounds().Dy()) {
					img = better
				}
			}
		}
		if img != nil {
			img = coverImage(img, size, radius)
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
				oldKey := r.artUsage.oldest()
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
				r.artUsage.remove(oldKey)
			}
			r.images[key] = b
			r.artUsage.touch(key)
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
	data, _ := readArtwork(resp.Body)
	return data
}

func (r *renderer) markFailed(key string) {
	if len(r.failed) >= 256 {
		for old := range r.failed {
			delete(r.failed, old)
			break
		}
	}
	r.failed[key] = time.Now()
}
