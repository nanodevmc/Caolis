package main

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxArtworkBytes = 8 << 20
const maxArtworkPixels = 16 << 20

func validArtworkDimensions(width, height int) bool {
	return width > 0 && height > 0 && width <= 8192 && height <= 8192 && width <= maxArtworkPixels/height
}

// Inspect the dimensions before allocating the decoded image.
func decodeArtwork(data []byte) image.Image {
	if len(data) == 0 || len(data) > maxArtworkBytes {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !validArtworkDimensions(cfg.Width, cfg.Height) {
		return nil
	}
	img, _, _ := image.Decode(bytes.NewReader(data))
	return img
}

func readArtwork(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxArtworkBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxArtworkBytes {
		return nil, errors.New("artwork exceeds size limit")
	}
	return data, nil
}

// coverImage scales directly from the original image to the display size.
func coverImage(src image.Image, size, radius int) *image.NRGBA {
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	if side <= 0 || size <= 0 {
		return nil
	}
	x, y := b.Min.X+(b.Dx()-side)/2, b.Min.Y+(b.Dy()-side)/2
	crop := image.Rect(x, y, x+side, y+side)
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Src, nil)
	roundAlpha(dst, radius)
	return dst
}

// Supersample just the corners, keeping the centre fully opaque.
func roundAlpha(dst *image.NRGBA, radius int) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	radius = min(radius, min(w, h)/2)
	if radius <= 0 {
		return
	}
	r := float64(radius)
	for y := 0; y < radius; y++ {
		for x := 0; x < radius; x++ {
			covered := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					dx := r - (float64(x) + (float64(sx)+0.5)/4)
					dy := r - (float64(y) + (float64(sy)+0.5)/4)
					if dx*dx+dy*dy <= r*r {
						covered++
					}
				}
			}
			if covered == 16 {
				continue
			}
			for _, point := range [][2]int{{x, y}, {w - 1 - x, y}, {x, h - 1 - y}, {w - 1 - x, h - 1 - y}} {
				i := dst.PixOffset(point[0], point[1]) + 3
				dst.Pix[i] = uint8(math.Round(float64(dst.Pix[i]) * float64(covered) / 16))
			}
		}
	}
}

func waveAmplitude(level float64) float64 {
	if math.IsNaN(level) || math.IsInf(level, 0) {
		return 0.1
	}
	return 0.1 + 0.88*math.Pow(max(0, min(1, level)), 0.75)
}

// Expand the range of recent peaks so compressed music still shows its dynamics.
func waveDisplayLevels(levels [64]float64) [64]float64 {
	low, high := 1.0, 0.0
	for i, level := range levels {
		if math.IsNaN(level) || math.IsInf(level, 0) {
			level = 0
		}
		level = max(0, min(1, level))
		levels[i] = level
		low, high = min(low, level), max(high, level)
	}
	if high-low < 0.03 {
		return levels
	}
	for i, level := range levels {
		levels[i] = 0.25*level + 0.75*(level-low)/(high-low)*min(1, high*2)
	}
	return levels
}
