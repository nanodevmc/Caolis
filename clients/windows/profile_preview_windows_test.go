//go:build windows

package main

import (
	"image/png"
	"os"
	"runtime"
	"testing"

	"github.com/lxn/walk"
)

func TestProfilePreview(t *testing.T) {
	path := os.Getenv("CAOLIS_PROFILE_PREVIEW")
	if path == "" {
		t.Skip("set CAOLIS_PROFILE_PREVIEW to render an offscreen preview")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer window.Dispose()
	r, err := newRenderer(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	bmp, err := walk.NewBitmapForDPI(walk.Size{Width: 1200, Height: 720}, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer bmp.Dispose()
	canvas, err := walk.NewCanvasFromImage(bmp)
	if err != nil {
		t.Fatal(err)
	}
	v := view{page: "profile", lang: "ru", theme: "dark-lime", profile: "Никита", profilePlays: 124, profileTracks: 38,
		profileArtists: []string{"madk1d · 42", "cupsize · 24"}, profileGenres: []string{"Hip-hop · 64"}, profileLanguages: []string{"Русский · 110"}}
	r.paint(canvas, buildScene(v, 1200, 720), walk.Rectangle{}, "", colors(v.theme), [64]float64{}, false, 0, "", 0, 0)
	canvas.Dispose()
	img, err := bmp.ToImage()
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
}
