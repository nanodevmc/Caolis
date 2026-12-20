//go:build windows

package app

import (
	"bytes"
	"image/png"
	"runtime"
	"testing"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/internal/profile"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/profileqr"
)

func TestProfileQRIsVisibleAndReadableOnCanvas(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Creating a Walk window initializes its shared GDI resources.
	owner, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Dispose()
	owner.SetSuspended(true)
	r, err := newRenderer(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	if err := r.prepareProfileQR(""); err == nil {
		t.Fatal("empty payload was accepted")
	}
	plain, err := (profile.Bundle{ProfileName: "Caolis", PreferredArtists: []string{"Nova"}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	qr, err := profile.EncryptQR(plain)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.prepareProfileQR(qr.Payload); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{250, 480} {
		bmp, err := walk.NewBitmap(walk.Size{Width: size, Height: size})
		if err != nil {
			t.Fatal(err)
		}
		canvas, err := walk.NewCanvasFromImage(bmp)
		if err != nil {
			bmp.Dispose()
			t.Fatal(err)
		}
		s := scene{items: []element{{kind: "qr", box: rect{0, 0, size, size}}}}
		r.paint(canvas, s, walk.Rectangle{}, "", colorscheme.Colors("dark-lime"), [64]float64{}, false, 0, qr.Payload, 0, 0)
		img, err := canvasImage(canvas)
		canvas.Dispose()
		bmp.Dispose()
		if err != nil {
			t.Fatal(err)
		}
		var data bytes.Buffer
		if err := png.Encode(&data, img); err != nil {
			t.Fatal(err)
		}
		got, err := profileqr.Read(&data)
		if err != nil || got != qr.Payload {
			t.Fatalf("%dpx QR is unreadable: %v", size, err)
		}
	}
}
