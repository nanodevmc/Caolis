//go:build windows

package ui

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"image"
	"math"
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

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
	"github.com/nanodevmc/caolis/windows/internal/app/wave"
)

//go:embed assets/MaterialIcons-Regular.ttf assets/MaterialIcons-Regular.codepoints assets/caolis.ico assets/caolis.png
var Assets embed.FS
var gdi = syscall.NewLazyDLL("gdi32.dll")

type Palette = colorscheme.Palette
type Renderer struct {
	Icons       map[string]rune
	Logo        *walk.Bitmap
	FontPath    string
	Lookup      func(context.Context, string, string, string) string
	find        func(string) (ArtData, bool)
	post        func(func())
	changed     func()
	ctx         context.Context
	cancel      context.CancelFunc
	fonts       map[string]*walk.Font
	nativeFonts map[nativeFontKey]win.HFONT
	brushes     map[walk.Color]*walk.SolidColorBrush
	images      map[string]*walk.Bitmap
	sleeves     map[string]*walk.Bitmap
	shapes      map[shapeKey]*walk.Bitmap
	shapeBytes  int
	workers     chan struct{}
	pending     map[string]bool
	failed      map[string]time.Time
	used        map[string]uint64
	tick        uint64
	closed      bool
	qr          *walk.Bitmap
	qrPayload   string
	qrModules   int
	waveClock   func() time.Time
	levels      [64]float64
	lastWave    time.Time
}
type ArtData struct {
	Data                                      []byte
	Path, Embedded, Url, Title, Artist, Album string
}

func NewRenderer(post func(func()), changed func(), find func(string) (ArtData, bool)) (*Renderer, error) {
	r := &Renderer{Icons: map[string]rune{}, fonts: map[string]*walk.Font{}, nativeFonts: map[nativeFontKey]win.HFONT{}, brushes: map[walk.Color]*walk.SolidColorBrush{},
		images: map[string]*walk.Bitmap{}, sleeves: map[string]*walk.Bitmap{}, shapes: map[shapeKey]*walk.Bitmap{}, pending: map[string]bool{}, failed: map[string]time.Time{}, used: map[string]uint64{},
		workers: make(chan struct{}, 2), post: post, changed: changed, find: find}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	codes, _ := Assets.ReadFile("assets/MaterialIcons-Regular.codepoints")
	for _, line := range strings.Split(string(codes), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 {
			if n, err := strconv.ParseInt(fields[1], 16, 32); err == nil {
				r.Icons[fields[0]] = rune(n)
			}
		}
	}
	dir, err := os.MkdirTemp("", "caolis-font-")
	if err != nil {
		r.cancel()
		return nil, err
	}
	r.FontPath = filepath.Join(dir, "MaterialIcons-Regular.ttf")
	font, _ := Assets.ReadFile("assets/MaterialIcons-Regular.ttf")
	if err = os.WriteFile(r.FontPath, font, 0600); err != nil {
		_ = os.Remove(dir)
		r.cancel()
		return nil, err
	}
	p, _ := syscall.UTF16PtrFromString(r.FontPath)
	n, _, loadErr := gdi.NewProc("AddFontResourceExW").Call(uintptr(unsafe.Pointer(p)), 0x10, 0)
	if n == 0 {
		_ = os.Remove(r.FontPath)
		_ = os.Remove(dir)
		r.cancel()
		return nil, fmt.Errorf("load icon font: %v", loadErr)
	}
	logo, _ := Assets.ReadFile("assets/caolis.png")
	if img, _, err := image.Decode(bytes.NewReader(logo)); err == nil {
		r.Logo, _ = walk.NewBitmapFromImage(img)
	}
	return r, nil
}
func (r *Renderer) Close() {
	if r == nil || r.closed {
		return
	}
	r.closed = true
	r.cancel()
	for _, f := range r.fonts {
		f.Dispose()
	}
	for _, f := range r.nativeFonts {
		win.DeleteObject(win.HGDIOBJ(f))
	}
	for _, b := range r.brushes {
		b.Dispose()
	}
	for _, b := range r.images {
		b.Dispose()
	}
	for _, b := range r.sleeves {
		b.Dispose()
	}
	for _, b := range r.shapes {
		b.Dispose()
	}
	if r.Logo != nil {
		r.Logo.Dispose()
	}
	if r.qr != nil {
		r.qr.Dispose()
	}
	if r.FontPath != "" {
		p, _ := syscall.UTF16PtrFromString(r.FontPath)
		gdi.NewProc("RemoveFontResourceExW").Call(uintptr(unsafe.Pointer(p)), 0x10, 0)
		_ = os.Remove(r.FontPath)
		_ = os.Remove(filepath.Dir(r.FontPath))
	}
}
func (r *Renderer) Font(size int, bold, icon bool) *walk.Font {
	key := fmt.Sprintf("%d:%t:%t", size, bold, icon)
	if f := r.fonts[key]; f != nil {
		return f
	}
	family := "Segoe UI"
	style := walk.FontStyle(0)
	if icon {
		family = "Material Icons"
	} else if bold {
		style = walk.FontBold
	}
	f, _ := walk.NewFont(family, max(7, (size*3+2)/4), style)
	r.fonts[key] = f
	return f
}
func Wr(b Rect) walk.Rectangle { return walk.Rectangle{X: b.X, Y: b.Y, Width: b.W, Height: b.H} }
func (r *Renderer) Fill(c *walk.Canvas, b Rect, col walk.Color, radius int) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	brush := r.brushes[col]
	if brush == nil {
		brush, _ = walk.NewSolidColorBrush(col)
		if brush == nil {
			return
		}
		r.brushes[col] = brush
	}
	radius = min(radius, min(b.W, b.H)/2)
	if radius > 0 {
		if r.smoothShape(c, b, col, radius) {
			return
		}
		_ = c.FillRoundedRectangle(brush, Wr(b), walk.Size{Width: 2 * radius, Height: 2 * radius})
	} else {
		_ = c.FillRectangle(brush, Wr(b))
	}
}

type shapeKey struct {
	W, H, Radius, DPI int
	Color             walk.Color
}

// GDI's rounded rectangles have hard edges. Cache coverage at the target
// pixel size so borders and transport controls stay smooth at every scale.
func (r *Renderer) smoothShape(c *walk.Canvas, b Rect, col walk.Color, radius int) bool {
	pixels := walk.RectangleFrom96DPI(Wr(b), c.DPI())
	w, h := pixels.Width, pixels.Height
	if w <= 0 || h <= 0 || w*h > 1000000 {
		return false
	}
	rad := min(min(w, h)/2, max(1, walk.IntFrom96DPI(radius, c.DPI())))
	key := shapeKey{w, h, rad, c.DPI(), col}
	if bitmap := r.shapes[key]; bitmap != nil {
		return c.DrawImageStretched(bitmap, Wr(b)) == nil
	}
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			coverage := 16
			if (x < rad || x >= w-rad) && (y < rad || y >= h-rad) {
				coverage = 0
				for sy := 0; sy < 4; sy++ {
					for sx := 0; sx < 4; sx++ {
						px, py := float64(x)+(float64(sx)+.5)/4, float64(y)+(float64(sy)+.5)/4
						dx := max(float64(rad)-px, px-float64(w-rad), 0)
						dy := max(float64(rad)-py, py-float64(h-rad), 0)
						if dx*dx+dy*dy <= float64(rad*rad) {
							coverage++
						}
					}
				}
			}
			i := im.PixOffset(x, y)
			im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = col.R(), col.G(), col.B(), byte(coverage*255/16)
		}
	}
	bitmap, err := walk.NewBitmapFromImageForDPI(im, c.DPI())
	if err != nil {
		return false
	}
	if r.shapeBytes+w*h*4 > 32*1024*1024 || len(r.shapes) >= 512 {
		for k, old := range r.shapes {
			old.Dispose()
			delete(r.shapes, k)
		}
		r.shapeBytes = 0
	}
	r.shapes[key] = bitmap
	r.shapeBytes += w * h * 4
	return c.DrawImageStretched(bitmap, Wr(b)) == nil
}
func (r *Renderer) PrepareProfileQR(payload string) error {
	if payload == "" {
		return fmt.Errorf("empty profile QR")
	}
	if r.qr != nil && r.qrPayload == payload {
		return nil
	}
	code, err := qrcode.New(payload, qrcode.Medium)
	if err != nil {
		return err
	}
	b, err := walk.NewBitmapFromImage(code.Image(-8))
	if err != nil {
		return err
	}
	if r.qr != nil {
		r.qr.Dispose()
	}
	r.qr, r.qrPayload, r.qrModules = b, payload, len(code.Bitmap())
	return nil
}

func (r *Renderer) Paint(c *walk.Canvas, s Scene, update walk.Rectangle, hover string, p Palette, input [64]float64, playing bool, phase float64, qr string, position, duration float64) {
	levels := spectrum(r, input, playing)
	var saved int32
	var clip Rect
	defer func() {
		if saved != 0 {
			win.RestoreDC(c.HDC(), saved)
		}
	}()
	for _, e := range s.Items {
		if e.clip != clip {
			if saved != 0 {
				win.RestoreDC(c.HDC(), saved)
				saved = 0
			}
			clip = e.clip
			if clip != (Rect{}) {
				saved = win.SaveDC(c.HDC())
				b := walk.RectangleFrom96DPI(Wr(clip), c.DPI())
				win.IntersectClipRect(c.HDC(), int32(b.X), int32(b.Y), int32(b.X+b.Width), int32(b.Y+b.Height))
			}
		}
		if update.Width > 0 && update.Height > 0 {
			bounds := e.Box.Intersect(Rect{update.X, update.Y, update.Width, update.Height})
			if bounds.W == 0 || bounds.H == 0 {
				continue
			}
		}
		fg := p[e.color]
		if e.fade > 0 && e.fadeBg != "" {
			fg = colorscheme.Mix(p[e.fadeBg], fg, 1-e.fade)
		}
		if e.Action != "" && e.Action == hover && e.Kind == "text" {
			fg = p["accent"]
		}
		switch e.Kind {
		case "panel":
			r.Fill(c, e.Box, p[e.background], e.radius)
		case "text":
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextEndEllipsis | walk.TextNoPrefix
			if e.wrap {
				flags = walk.TextWordbreak | walk.TextWordEllipsis | walk.TextNoPrefix
			}
			if e.center {
				flags |= walk.TextCenter
			}
			r.drawText(c, e.Text, e.size, e.bold, false, fg, e.Box, flags)
		case "time":
			value := position
			if e.Text == "duration" {
				value = duration
			}
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextNoPrefix
			if e.center {
				flags |= walk.TextCenter
			}
			r.drawText(c, clockText(value), 12, false, false, fg, e.Box, flags)
		case "icon":
			if ch, ok := r.Icons[e.Text]; ok {
				r.drawText(c, string(ch), e.size, false, true, fg, e.Box, walk.TextVCenter|walk.TextCenter|walk.TextSingleLine|walk.TextNoPrefix)
			}
		case "logo":
			if r.Logo != nil {
				_ = c.DrawImageStretched(r.Logo, Wr(e.Box))
			}
		case "art":
			if e.artSize > 0 {
				r.Fill(c, e.Box, p[e.background], 0)
			} else {
				r.Fill(c, e.Box, p[e.background], e.radius)
			}
			coverWidth, coverRadius := e.Box.W, e.radius
			if e.artSize > 0 {
				coverWidth, coverRadius = e.artSize, e.artRadius
			}
			size := min(1024, max(1, (coverWidth*max(96, c.DPI())+95)/96))
			radius := min(size/2, coverRadius*size/max(1, coverWidth))
			if b := r.art(e.Text, size, radius); b != nil {
				_ = c.DrawImageStretched(b, Wr(e.Box))
			} else if e.Box.W >= 140 && !e.moving && e.artSize == 0 {
				record(c, r, e.Box, p, 0)
			} else if ch, ok := r.Icons["graphic_eq"]; ok {
				r.drawText(c, string(ch), min(28, e.Box.W/2), false, true, p["muted"], e.Box, walk.TextVCenter|walk.TextCenter|walk.TextSingleLine)
			}
		case "record":
			record(c, r, e.Box, p, phase)
		case "sleeve":
			featureSleeve(c, r, e.Box, p)
		case "wave":
			n := min(64, max(12, e.Box.W/8))
			for i := 0; i < n; i++ {
				amp := .15 + .35*math.Pow(math.Sin(float64(i)*.19), 2)
				if playing {
					amp = wave.FastAmplitude(levels[i*64/n])
				}
				x := e.Box.X + i*e.Box.W/n
				h := max(3, int(float64(e.Box.H)*amp))
				radius := 2
				if e.moving {
					radius = 0
				}
				r.Fill(c, Rect{x, e.Box.Y + (e.Box.H-h)/2, max(2, e.Box.W/n/2), h}, fg, radius)
			}
		case "seekbar", "slider":
			f := 0.0
			if e.Kind == "slider" {
				f = s.Volume
			} else if duration > 0 && !math.IsNaN(duration) && !math.IsInf(duration, 0) && !math.IsNaN(position) {
				f = max(0, min(1, position/duration))
			}
			b := e.Box
			x := b.X + int(float64(b.W)*f)
			y := b.Y + b.H/2
			r.Fill(c, Rect{b.X, y - 2, b.W, 4}, p["surface3"], 2)
			r.Fill(c, Rect{b.X, y - 2, x - b.X, 4}, p["accent"], 2)
			r.Fill(c, Rect{x - 5, y - 5, 10, 10}, p["accent"], 5)
		case "lyric-line":
			flags := walk.TextVCenter | walk.TextSingleLine | walk.TextEndEllipsis | walk.TextNoPrefix
			r.drawText(c, e.Text, e.size, false, false, fg, e.Box, flags)
			if n := LyricVisualStep(e, position); n > 0 {
				r.drawText(c, lyrictext.Prefix(e.Text, n), e.size, false, false, p["accent"], e.Box, flags)
			}
		case "qr":
			r.Fill(c, e.Box, colorscheme.Hex(0xffffff), 0)
			if r.qr != nil && qr == r.qrPayload {
				n := max(1, r.qrModules)
				unit := max(1, min(e.Box.W, e.Box.H)/n)
				side := n * unit
				_ = c.DrawImageStretched(r.qr, Wr(Rect{e.Box.X + (e.Box.W-side)/2, e.Box.Y + (e.Box.H-side)/2, side, side}))
			} else {
				r.drawText(c, e.Text, 14, false, false, colorscheme.Hex(0x252525), e.Box.Inset(12), walk.TextCenter|walk.TextVCenter|walk.TextWordbreak)
			}
		}
	}
}

func spectrum(r *Renderer, input [64]float64, playing bool) [64]float64 {
	if !playing {
		r.lastWave = time.Time{}
		r.levels = [64]float64{}
		return r.levels
	}
	now := time.Now()
	if r.waveClock != nil {
		now = r.waveClock()
	}
	if r.lastWave.IsZero() || now.Sub(r.lastWave) >= 16*time.Millisecond {
		elapsed := now.Sub(r.lastWave)
		if r.lastWave.IsZero() {
			elapsed = 16 * time.Millisecond
		}
		r.levels = wave.Smooth(r.levels, wave.DisplayLevels(input), elapsed)
		r.lastWave = now
	}
	return r.levels
}

func record(c *walk.Canvas, r *Renderer, b Rect, p Palette, angle float64) {
	d := min(b.W, b.H)
	if d < 12 {
		return
	}
	x, y := b.X+(b.W-d)/2, b.Y+(b.H-d)/2
	r.Fill(c, Rect{x, y, d, d}, p["surface2"], d/2)
	step := max(4, d/24)
	for inset := step; inset < d/2-step; inset += step {
		col := colorscheme.Mix(p["surface2"], p["accent"], .12+float64(inset)/float64(d)*.15)
		r.Fill(c, Rect{x + inset, y + inset, d - 2*inset, d - 2*inset}, col, (d-2*inset)/2)
		r.Fill(c, Rect{x + inset + 1, y + inset + 1, d - 2*inset - 2, d - 2*inset - 2}, p["surface2"], (d-2*inset-2)/2)
	}
	center := max(8, d/4)
	r.Fill(c, Rect{x + (d-center)/2, y + (d-center)/2, center, center}, p["accent"], center/2)
	hole := max(3, d/22)
	r.Fill(c, Rect{x + (d-hole)/2, y + (d-hole)/2, hole, hole}, p["bg"], hole/2)
	if d >= 80 {
		mark := max(3, d/32)
		cx := x + d/2 + int(math.Cos(angle)*float64(d)*.39)
		cy := y + d/2 + int(math.Sin(angle)*float64(d)*.39)
		r.Fill(c, Rect{cx - mark/2, cy - mark/2, mark, mark}, p["accent"], mark/2)
	}
}

// Render the sleeve at twice the device resolution, then average the pixels.
// This also smooths the curved print lines on 100% displays.
func featureSleeve(c *walk.Canvas, r *Renderer, b Rect, p Palette) {
	key := fmt.Sprintf("%dx%d:%d:%d:%d:%d", b.W, b.H, c.DPI(), p["bg"], p["accent"], p["surface3"])
	if cached := r.sleeves[key]; cached != nil {
		_ = c.DrawImageStretched(cached, Wr(b))
		return
	}
	pixel := walk.RectangleFrom96DPI(Wr(b), c.DPI())
	w, h := pixel.Width, pixel.Height
	bitmap, err := walk.NewBitmapForDPI(walk.Size{Width: w * 2, Height: h * 2}, 96)
	if err != nil {
		return
	}
	canvas, err := walk.NewCanvasFromImage(bitmap)
	if err != nil {
		bitmap.Dispose()
		return
	}
	r.Fill(canvas, Rect{0, 0, w * 2, h * 2}, p["hero"], 0)
	drawFeatureSleeve(canvas, r, Rect{0, 0, w * 2, h * 2}, p)
	canvas.Dispose()
	source, err := bitmap.ToImage()
	bitmap.Dispose()
	if err != nil {
		return
	}
	down := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var red, green, blue uint32
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					r, g, b, _ := source.At(2*x+dx, 2*y+dy).RGBA()
					red, green, blue = red+r, green+g, blue+b
				}
			}
			i := down.PixOffset(x, y)
			down.Pix[i], down.Pix[i+1], down.Pix[i+2], down.Pix[i+3] = byte(red/4>>8), byte(green/4>>8), byte(blue/4>>8), 255
		}
	}
	bitmap, err = walk.NewBitmapFromImageForDPI(down, c.DPI())
	if err != nil {
		return
	}
	if len(r.sleeves) >= 12 {
		for k, old := range r.sleeves {
			old.Dispose()
			delete(r.sleeves, k)
			break
		}
	}
	r.sleeves[key] = bitmap
	_ = c.DrawImageStretched(bitmap, Wr(b))
}

func drawFeatureSleeve(c *walk.Canvas, r *Renderer, b Rect, p Palette) {
	d := min(b.H-8, b.W*2/3)
	if d < 24 {
		return
	}
	x, y := b.X+b.W-d-6, b.Y+(b.H-d)/2
	r.Fill(c, Rect{x, y, d, d}, p["bg"], d/2)
	groove := colorscheme.Mix(p["bg"], p["muted"], .28)
	for inset := max(3, d/35); inset < d/2-3; inset += max(3, d/35) {
		r.Fill(c, Rect{x + inset, y + inset, d - 2*inset, d - 2*inset}, groove, (d-2*inset)/2)
		r.Fill(c, Rect{x + inset + 1, y + inset + 1, d - 2*inset - 2, d - 2*inset - 2}, p["bg"], (d-2*inset-2)/2)
	}
	label := d / 4
	r.Fill(c, Rect{x + (d-label)/2, y + (d-label)/2, label, label}, p["accent"], label/2)
	hole := max(3, d/35)
	r.Fill(c, Rect{x + (d-hole)/2, y + (d-hole)/2, hole, hole}, p["bg"], hole/2)
	cover := d * 9 / 10
	sx, sy := b.X+6, b.Y+(b.H-cover)/2
	r.Fill(c, Rect{sx + 3, sy + 3, cover, cover}, p["bg"], 2)
	r.Fill(c, Rect{sx, sy, cover, cover}, p["surface3"], 2)
	ink := colorscheme.Mix(p["surface3"], p["accent"], .78)
	soft := colorscheme.Mix(p["surface3"], p["accent"], .42)
	for line := 0; line < 15; line++ {
		col := soft
		if line%4 == 0 {
			col = ink
		}
		for px := 5; px < cover-5; px += 2 {
			t := float64(px) / float64(cover)
			yy := float64(cover)*(.16+float64(line)*.043) +
				float64(cover)*.12*math.Sin(t*5.2+float64(line)*.13)
			py := int(yy)
			if py >= 4 && py < cover-4 {
				r.Fill(c, Rect{sx + px, sy + py, 2, max(1, cover/100)}, col, 0)
			}
		}
	}
	r.Fill(c, Rect{sx + 6, sy + cover - max(5, cover/18), max(8, cover/4), 2}, p["accent"], 0)
}
