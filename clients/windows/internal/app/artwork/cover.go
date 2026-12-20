package artwork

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

const MaxBytes = 8 << 20
const MaxPixels = 16 << 20

func ValidDimensions(width, height int) bool {
	return width > 0 && height > 0 && width <= 8192 && height <= 8192 && width <= MaxPixels/height
}

// Inspect the dimensions before allocating the decoded image.
func Decode(data []byte) image.Image {
	if len(data) == 0 || len(data) > MaxBytes {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !ValidDimensions(cfg.Width, cfg.Height) {
		return nil
	}
	img, _, _ := image.Decode(bytes.NewReader(data))
	return img
}

func Read(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBytes {
		return nil, errors.New("artwork exceeds size limit")
	}
	return data, nil
}

// CoverImage scales directly from the original image to the display size.
func CoverImage(src image.Image, size, radius int) *image.NRGBA {
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	if side <= 0 || size <= 0 {
		return nil
	}
	x, y := b.Min.X+(b.Dx()-side)/2, b.Min.Y+(b.Dy()-side)/2
	crop := image.Rect(x, y, x+side, y+side)
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Src, nil)
	RoundAlpha(dst, radius)
	return dst
}

// Supersample just the corners, keeping the centre fully opaque.
func RoundAlpha(dst *image.NRGBA, radius int) {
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
