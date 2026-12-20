//go:build windows

package ui

import (
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
)

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

// Render the production waveform from synthetic PCM. No audio device is used.
// Set CAOLIS_WAVE_QA to export silent video frames to a directory.
func TestWaveRespondsToSyntheticPCM(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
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
	const width, height, fps = 640, 100, 30
	frameTime := time.Unix(1, 0)
	r.waveClock = func() time.Time {
		frameTime = frameTime.Add(time.Second / fps)
		return frameTime
	}
	bitmap, err := walk.NewBitmapForDPI(walk.Size{Width: width, Height: height}, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer bitmap.Dispose()
	canvas, err := walk.NewCanvasFromImage(bitmap)
	if err != nil {
		t.Fatal(err)
	}
	defer canvas.Dispose()
	s := Scene{Items: []Element{
		{Kind: "panel", Box: Rect{0, 0, width, height}, background: "surface"},
		{Kind: "wave", Box: Rect{10, 10, width - 20, height - 20}, Text: "player", color: "accent"},
	}}
	dir := os.Getenv("CAOLIS_WAVE_QA")
	frames := 8
	if dir != "" {
		frames = 90
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	var output model.AudioOutput // measurement only, never initialized as a device
	pcm := make([]byte, (model.SampleRate/fps)*model.BytesPerFrame)
	var previous []byte
	changes := 0
	for frame := 0; frame < frames; frame++ {
		for i := 0; i < len(pcm)/model.BytesPerFrame; i++ {
			time := float64(frame*(model.SampleRate/fps)+i) / model.SampleRate
			amplitude := 0.1 + 0.75*math.Pow(math.Sin(time*8), 2)
			value := int16(30000 * amplitude * math.Sin(time*440*2*math.Pi))
			binary.LittleEndian.PutUint16(pcm[i*4:], uint16(value))
			binary.LittleEndian.PutUint16(pcm[i*4+2:], uint16(value))
		}
		output.Measure(pcm)
		var levels [64]float64
		for i := range levels {
			levels[i] = output.Levels[(output.LevelIndex+1+i)%len(levels)]
		}
		r.Paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors("dark-lime"), levels, true, 0, "", 0, 0)
		im, err := canvasImage(canvas)
		if err != nil {
			t.Fatal(err)
		}
		if previous != nil && !bytes.Equal(previous, im.Pix) {
			changes++
		}
		previous = im.Pix
		if dir != "" {
			file, err := os.Create(filepath.Join(dir, fmt.Sprintf("wave-%03d.png", frame)))
			if err != nil {
				t.Fatal(err)
			}
			encodeErr := png.Encode(file, im)
			closeErr := file.Close()
			if encodeErr != nil || closeErr != nil {
				t.Fatalf("write frame: %v, %v", encodeErr, closeErr)
			}
		}
	}
	if changes < frames/2 {
		t.Fatalf("waveform changed only %d times in %d frames", changes, frames)
	}
}
