//go:build windows

package ui

import (
	"image/png"
	"os"
	"runtime"
	"testing"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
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
	window.SetSuspended(true)
	r, err := NewRenderer(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	bmp, err := walk.NewBitmapForDPI(walk.Size{Width: 1200, Height: 720}, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer bmp.Dispose()
	canvas, err := walk.NewCanvasFromImage(bmp)
	if err != nil {
		t.Fatal(err)
	}
	v := View{Page: "profile", Lang: "ru", Theme: "dark-lime", Profile: "Никита", ProfilePlays: 124, ProfileTracks: 38,
		ProfileArtists: []string{"madk1d · 42", "cupsize · 24"}, ProfileGenres: []string{"Hip-hop · 64"}, ProfileLanguages: []string{"Русский · 110"}}
	r.Paint(canvas, BuildScene(v, 1200, 720), walk.Rectangle{}, "", colorscheme.Colors(v.Theme), [64]float64{}, false, 0, "", 0, 0)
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
