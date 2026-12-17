package main

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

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
