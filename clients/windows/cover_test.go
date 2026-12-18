package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"strings"
	"testing"
)

func TestDecodeArtworkFormatsAndDimensions(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for name, encode := range map[string]func(*bytes.Buffer) error{
		"png":  func(b *bytes.Buffer) error { return png.Encode(b, img) },
		"jpeg": func(b *bytes.Buffer) error { return jpeg.Encode(b, img, nil) },
		"gif":  func(b *bytes.Buffer) error { return gif.Encode(b, img, nil) },
	} {
		var b bytes.Buffer
		if err := encode(&b); err != nil || decodeArtwork(b.Bytes()) == nil {
			t.Errorf("%s decode failed: %v", name, err)
		}
	}
	// golang.org/x/image's small lossless WebP test fixture.
	webp, err := base64.StdEncoding.DecodeString("UklGRrIBAABXRUJQVlA4TKUBAAAvSsAYAA8w//M///MfeJAkbXvaSG7m8Q3GfYSBJekwQztm/IcZlgwnmWImn2BK7aFmBtnVir6q//8VOkFE/xm4baTIu8c48ArEo6+B3zFKYln3pqClSCKX0begFTAXFOLXHSyF8cCNcZEG4OywuA4KVVfJCiArU7GAgJI8+lJP/OKMT/fBAjevg1cYB7YVkFuWga2lyPi5I0HFy5YTpWIHg0RZpkniRVW9odHAKOwosWuOGdxIyn2OvaCDvhg/we6TwadPBPbqBV58MsLmMJ8yZnOWk8SRz4N+QoyPL+MnamzMvcE1rHNEr91F9GKZPVUcS9w7PhhH36suB9qPeYb/oLk6cuTiJ0wOK3m5h1cKjW6EVZCYMK7dxcKCBdgP9HkKr9gkAO2P8GKZGWVdIAatQa+1IDpt6qyorVwdy01xdW8Jkfk6xjEXmVQQ+HQdFr6OKhIN34dXWq0+0qr6EJSCeeVLH9+gvGTLyqM65PQ44ihzlTXxQKjKbAvshXgir7Lil9w4L2bvMycmjQcqXaMCO6BlY28i+FOLzbfI1vEqxAhotocAAA==")
	if err != nil || decodeArtwork(webp) == nil {
		t.Fatalf("WebP decode failed: %v", err)
	}
	for _, size := range [][2]int{{0, 1}, {-1, 2}, {8192, 8192}, {8193, 1}, {1, 8193}} {
		if validArtworkDimensions(size[0], size[1]) {
			t.Errorf("accepted oversized dimensions %v", size)
		}
	}
	if !validArtworkDimensions(4096, 4096) || decodeArtwork([]byte("invalid")) != nil {
		t.Fatal("incorrect artwork validation")
	}
}

func TestArtworkSizeLimit(t *testing.T) {
	if data, err := readArtwork(strings.NewReader("cover")); err != nil || string(data) != "cover" {
		t.Fatalf("small artwork: %q, %v", data, err)
	}
	if data, err := readArtwork(strings.NewReader(strings.Repeat("x", maxArtworkBytes+1))); err == nil || data != nil {
		t.Fatal("oversized artwork was accepted")
	}
}

func TestCoverScalingAndCorners(t *testing.T) {
	src := image.NewNRGBA(image.Rect(10, 20, 110, 80))
	for y := 20; y < 80; y++ {
		for x := 10; x < 110; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 2), G: uint8(y * 2), B: 80, A: 255})
		}
	}
	dst := coverImage(src, 120, 12)
	if dst == nil || dst.Bounds().Dx() != 120 {
		t.Fatal("wrong size")
	}
	if dst.NRGBAAt(0, 0).A != 0 || dst.NRGBAAt(60, 60).A != 255 {
		t.Fatal("wrong corner mask")
	}
	partial := false
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			a := dst.NRGBAAt(x, y).A
			if a > 0 && a < 255 {
				partial = true
			}
		}
	}
	if !partial {
		t.Fatal("expected antialiased edge")
	}
	if coverImage(image.NewRGBA(image.Rect(0, 0, 0, 0)), 10, 2) != nil {
		t.Fatal("empty source")
	}
}

func TestWaveAmplitude(t *testing.T) {
	if waveAmplitude(0) >= waveAmplitude(.25) || waveAmplitude(.25) >= waveAmplitude(.8) || waveAmplitude(.8) >= waveAmplitude(1) {
		t.Fatal("wave must respond to level")
	}
	if waveAmplitude(2) > 1 || waveAmplitude(-1) < 0 || math.IsNaN(waveAmplitude(math.NaN())) {
		t.Fatal("wave bounds")
	}
}

func TestWaveDisplayLevelsPreserveDynamics(t *testing.T) {
	var levels [64]float64
	for i := range levels {
		levels[i] = 0.6
	}
	levels[0], levels[1] = 0.4, 0.8
	display := waveDisplayLevels(levels)
	if display[1]-display[0] <= levels[1]-levels[0] {
		t.Fatal("compressed audio dynamics were not expanded")
	}
	for _, level := range waveDisplayLevels([64]float64{}) {
		if level != 0 {
			t.Fatal("silence should remain silent")
		}
	}
}
