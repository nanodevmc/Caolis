//go:build windows

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lxn/walk"
	"github.com/lxn/win"
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/internal/online"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
)

// TestInteractiveVisualQA opens an isolated copy of the real Windows surface.
// It never creates an audio output, starts a device, or uses the user's data.
// Close the window to finish the test.
func TestInteractiveVisualQA(t *testing.T) {
	if os.Getenv("CAOLIS_UI_QA") != "1" {
		t.Skip("interactive visual QA is opt-in")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	root := t.TempDir()
	mw, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer mw.Dispose()
	_ = mw.SetTitle("Caolis · Visual QA")
	win.SetMenu(mw.Handle(), 0)
	mw.StatusBar().SetVisible(false)
	mw.SetToolBar(nil)
	if err := setFillLayout(mw); err != nil {
		t.Fatal(err)
	}
	_ = mw.SetClientSize(walk.Size{Width: 1000, Height: 620})
	_ = mw.SetMinMaxSize(walk.Size{Width: 720, Height: 440}, walk.Size{})
	fitWindow(mw)
	d := &desktop{main: &surface{window: mw}, intro: 1, stop: make(chan struct{})}
	editHost = d
	defer func() { editHost = nil }()
	post := func(f func()) { mw.Synchronize(f) }
	d.m, err = newModel(root, post, func() { d.refresh() })
	if err != nil {
		t.Fatal(err)
	}
	if err := d.m.settings.Update(func(s *preferences.Settings) {
		s.Language = "ru"
		s.HideToTrayOnClose = false
	}); err != nil {
		t.Fatal(err)
	}
	d.r, err = newRenderer(post, func() { d.invalidate() }, d.findArt)
	if err != nil {
		t.Fatal(err)
	}
	defer d.r.close()
	if err := d.initSurface(d.main); err != nil {
		t.Fatal(err)
	}
	d.edit, err = walk.NewLineEdit(mw)
	if err != nil {
		t.Fatal(err)
	}
	defer d.edit.Dispose()
	d.edit.SetFont(d.r.font(15, false, false))
	d.edit.SetVisible(false)
	_ = mw.Children().Remove(d.edit)
	style := uint32(win.GetWindowLong(d.edit.Handle(), win.GWL_STYLE))
	win.SetWindowLong(d.edit.Handle(), win.GWL_STYLE, int32((style&^win.WS_POPUP)|win.WS_CHILD))
	win.SetParent(d.edit.Handle(), d.main.widget.Handle())
	if err := installEditHost(d); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if d.editBrush != 0 {
			win.DeleteObject(win.HGDIOBJ(d.editBrush))
		}
	}()
	// Use the production edit path. The fixture has no audio output.
	d.edit.TextChanged().Attach(func() {
		d.queueEditSearch()
	})
	d.edit.KeyDown().Attach(func(k walk.Key) {
		if k == walk.KeyEscape {
			_ = d.main.widget.SetFocus()
			d.m.goPage("home")
		}
	})
	cover := image.NewNRGBA(image.Rect(0, 0, 320, 320))
	for y := 0; y < 320; y++ {
		for x := 0; x < 320; x++ {
			cover.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 255 / 319), G: uint8(y * 180 / 319), B: 110, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, cover); err != nil {
		t.Fatal(err)
	}
	var tracks []domain.Track
	for i, title := range []string{"Длинное название трека для проверки обрезки текста", "Вторая композиция", "Третий трек", "Fourth track", "Пятая композиция", "Шестой трек", "Седьмой трек", "Восьмой трек"} {
		tracks = append(tracks, domain.Track{ID: filepath.Join("fixture", string(rune('a'+i))), Title: title, Artist: "Тестовый исполнитель", Artwork: encoded.Bytes(), DurationSeconds: 243})
	}
	d.m.local.Merge(tracks)
	if err := d.m.queue.Restore(player.State{Queue: tracks, CurrentID: tracks[0].ID, Position: 64}); err != nil {
		t.Fatal(err)
	}
	d.m.activeTrack, d.m.hasActive = tracks[0], true
	d.m.position, d.m.duration = 64, 243
	d.m.refreshTracks()
	// Optional scenes make visual regressions reproducible with paused data.
	switch os.Getenv("CAOLIS_UI_QA_SCENE") {
	case "lyrics":
		d.m.page = "lyrics"
		d.m.previousPage = "home"
		d.m.lyricTrack = tracks[0]
		d.m.lyric = &lyrics.Record{Source: "Visual QA"}
		d.m.lyricID = 1
		for i := 0; i < 80; i++ {
			d.m.lyricLines = append(d.m.lyricLines, lyricLine{at: float64(i * 3), text: strings.Repeat("Длинная строка для проверки переноса текста песни ", 3)})
		}
	case "full":
		d.m.page = "full"
	case "settings":
		d.m.page = "settings"
	case "profile":
		d.m.page = "profile"
		if err := d.m.settings.Update(func(s *preferences.Settings) { s.ProfileName = "Listener" }); err != nil {
			t.Fatal(err)
		}
		for i, lang := range []string{"ru", "Russian", "en"} {
			track := domain.Track{ID: lang, Language: lang}
			for j := 0; j < 3-i; j++ {
				if err := d.m.stats.RecordPlay(track, time.Now()); err != nil {
					t.Fatal(err)
				}
			}
		}
	case "qr":
		d.m.page = "qr"
		d.qrCode = "0123456789012345"
		d.qrPayload = "caolis-profile:v3:visual-qa-fixture"
		if err := d.r.prepareProfileQR(d.qrPayload); err != nil {
			t.Fatal(err)
		}
	case "artist":
		d.m.page, d.m.artist = "artist", tracks[0].Artist
		d.m.artistInfo = &online.ArtistInfo{Name: d.m.artist, Summary: "Тестовая информация об исполнителе для проверки адаптивной карточки."}
		d.m.artistTracks = tracks
		d.m.refreshTracks()
	}
	mw.Closing().Attach(func(_ *bool, _ walk.CloseReason) {
		d.exiting = true
		d.shutdown()
	})
	d.refresh()
	go d.animate()
	mw.Show()
	_ = d.main.widget.SetFocus()
	if os.Getenv("CAOLIS_UI_QA_SCENE") == "mini" {
		d.toggleMini()
		if d.mini != nil {
			w := d.mini.window
			_ = w.SetTitle("Caolis · Visual QA Mini")
			// Expose this fixture to window inspection tools that omit tool windows.
			ex := uint32(win.GetWindowLong(w.Handle(), win.GWL_EXSTYLE)) &^ win.WS_EX_TOOLWINDOW
			win.SetWindowLong(w.Handle(), win.GWL_EXSTYLE, int32(ex))
			win.SetWindowPos(w.Handle(), 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE|win.SWP_FRAMECHANGED)
		}
	}
	mw.Run()
}
