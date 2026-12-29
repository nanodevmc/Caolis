//go:build windows

package desktop

import (
	audiodevice "github.com/nanodevmc/caolis/windows/internal/app/audiodevice"
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
	ui "github.com/nanodevmc/caolis/windows/internal/app/ui"
)

import (
	"errors"
	"log"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
	caolis "github.com/nanodevmc/caolis"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/core/logging"
	"github.com/nanodevmc/caolis/core/lyrics"
	"github.com/nanodevmc/caolis/core/netcache"
	"github.com/nanodevmc/caolis/core/preferences"
	"github.com/nanodevmc/caolis/core/profile"
	"github.com/nanodevmc/caolis/core/releaseinfo"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/instance"
	"github.com/nanodevmc/caolis/windows/internal/app/lifecycle"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/miniwindow"
	"github.com/nanodevmc/caolis/windows/internal/app/outputswitch"
	"github.com/nanodevmc/caolis/windows/internal/app/profileqr"
	"github.com/nanodevmc/caolis/windows/internal/app/storage"
	"github.com/nanodevmc/caolis/windows/internal/app/updater"
	"github.com/nanodevmc/caolis/windows/internal/app/windowframe"
)

type surface struct {
	window               *walk.MainWindow
	widget               *walk.CustomWidget
	mini                 bool
	scene                ui.Scene
	view                 ui.View
	palette              ui.Palette
	pressed, drag, hover string
	active               ui.Rect
	focus                int
	miniResize           *miniwindow.ResizeState
}

// Keep at most one animation callback in the UI queue. A slow paint or a
// modal dialog must not accumulate hundreds of stale frames.
type frameGate struct{ pending atomic.Bool }

func (g *frameGate) post(schedule func(func()), frame func()) bool {
	if !g.pending.CompareAndSwap(false, true) {
		return false
	}
	schedule(func() {
		defer g.pending.Store(false)
		frame()
	})
	return true
}

type desktop struct {
	sounds                      *uiSounds
	m                           *model.Model
	main, mini                  *surface
	edit                        *walk.LineEdit
	tray                        *walk.NotifyIcon
	trayActions                 []*walk.Action
	trayLanguage                string
	r                           *ui.Renderer
	icon                        *walk.Icon
	intro                       int
	qrPayload, qrCode           string
	qrFull                      string
	qrFrames                    []string
	qrIndex                     int
	qrLegacy                    bool
	qrImport                    profileqr.Collector
	updateRelease               *releaseinfo.Release
	updateBusy                  bool
	updateStatus                string
	phase                       float64
	lastFrame, lastSave         time.Time
	stop                        chan struct{}
	shutdownDone                chan struct{}
	exitGuard                   *lifecycle.ExitWatchdog
	exiting, settingEdit        bool
	editRect                    ui.Rect
	editLanguage, editTheme     string
	captionTheme                string
	captionSet                  bool
	caption                     *walk.CustomWidget
	editBrush                   win.HBRUSH
	outputs                     []audiodevice.Device
	outputDesired               string
	outputBusy                  bool
	outputSwitch                *outputswitch.Switch
	outputRetry                 time.Time
	defaultOutputID             string
	seenOutputs, defaultChanged bool
	audioEnabled, audioInit     bool
	lastAudioInit               time.Time
	lastOutputCheck             time.Time
	seekDragging                bool
	pendingSeek                 float64
	lyricHold                   time.Time
	lastLyricIndex              int
	lastLyricID                 int
	lyricLayout                 ui.LyricLayoutCache
	lastVolume                  float64
	playbackActive              atomic.Bool
	ambientEnabled              atomic.Bool
	frames                      frameGate
	searchQueued                bool
	transition                  *playerTransition
	drawer                      *lyricsDrawerTransition
}

type playerTransition struct {
	started          time.Time
	base, foreground ui.Scene
	opening          bool
}

type lyricsDrawerTransition struct {
	started  time.Time
	from, to int
	closing  bool
}

var systemParametersInfo = syscall.NewLazyDLL("user32.dll").NewProc("SystemParametersInfoW")

func systemClientAnimationsEnabled() bool {
	const getClientAreaAnimation = 0x1042
	var enabled int32
	ok, _, _ := systemParametersInfo.Call(getClientAreaAnimation, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	return ok == 0 || enabled != 0
}

func (d *desktop) animationsEnabled() bool {
	mode := d.m.Settings.SnapshotPreferences().Animations
	if mode == "system" {
		return systemClientAnimationsEnabled()
	}
	return mode != "off"
}

func Run() {
	runtime.LockOSThread()
	if base, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(base, "Caolis")
		_ = os.MkdirAll(dir, 0700)
		if f, err := logging.Open(filepath.Join(dir, "caolis.log")); err == nil {
			defer f.Close()
			log.SetOutput(logging.RedactURLs(f))
		}
	}
	defer func() {
		if e := recover(); e != nil {
			log.Printf("panic: %v\n%s", e, debug.Stack())
			panic(e)
		}
	}()
	log.Print("starting Caolis")
	if err := run(); err != nil {
		walk.MsgBox(nil, "Caolis", err.Error(), walk.MsgBoxIconError)
	}
}

func run() error {
	guard := lifecycle.NewExitWatchdog(12*time.Second, os.Exit)
	defer guard.Finish()
	instance, primary, err := instance.Acquire(instance.Name)
	if err != nil {
		return err
	}
	if !primary {
		return nil
	}
	defer instance.Close()
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	root, err := storage.PrepareDataDirectory(base)
	if err != nil {
		return err
	}
	_ = netcache.Configure(filepath.Join(root, "network-cache"))
	mw, err := walk.NewMainWindow()
	if err != nil {
		return err
	}
	defer mw.Dispose()
	log.Print("main window created")
	_ = mw.SetTitle("Caolis")
	win.SetMenu(mw.Handle(), 0)
	mw.StatusBar().SetVisible(false)
	mw.SetToolBar(nil)
	if err = setFillLayout(mw); err != nil {
		return err
	}
	_ = mw.SetClientSize(walk.Size{Width: 1200, Height: 720})
	_ = mw.SetMinMaxSize(walk.Size{Width: 720, Height: 440}, walk.Size{})
	fitWindow(mw)
	d := &desktop{main: &surface{window: mw}, intro: 1, stop: make(chan struct{}), audioEnabled: true, exitGuard: guard}
	if saved, e := os.ReadFile(filepath.Join(root, "output-device.txt")); e == nil {
		d.outputDesired = strings.TrimSpace(string(saved))
	}
	editHost = d
	post := func(f func()) { mw.Synchronize(f) }
	d.m, err = model.NewModel(root, post, func() { d.refresh() })
	if err != nil {
		return err
	}
	log.Print("model created")
	d.sounds = newUISounds()
	defer d.sounds.close()
	d.r, err = ui.NewRenderer(post, func() { d.invalidate() }, d.findArt)
	if err != nil {
		return err
	}
	defer d.r.Close()
	go storage.RunTemporaryCleanup(d.stop, root, filepath.Dir(d.r.FontPath))
	log.Print("renderer created")
	d.r.Lookup = d.m.Remote.LookupArtwork
	iconPath := filepath.Join(filepath.Dir(d.r.FontPath), "caolis.ico")
	b, _ := ui.Assets.ReadFile("assets/caolis.ico")
	_ = os.WriteFile(iconPath, b, 0600)
	d.icon, err = walk.NewIconFromFile(iconPath)
	if err != nil {
		log.Printf("load tray icon: %v", err)
	}
	if d.icon != nil {
		_ = mw.SetIcon(d.icon)
		defer d.icon.Dispose()
	}
	theme := d.m.Settings.SnapshotPreferences().Theme
	if !windowframe.ApplyTheme(mw.Handle(), theme) {
		if err := d.installCustomTitleBar(); err != nil {
			log.Printf("custom title bar: %v", err)
		}
	}
	d.captionTheme, d.captionSet = theme, true
	if err = d.initSurface(d.main); err != nil {
		return err
	}
	d.edit, err = walk.NewLineEdit(mw)
	if err != nil {
		return err
	}
	d.edit.SetFont(d.r.Font(15, false, false))
	d.edit.SetVisible(false)
	// Keep the edit control above the canvas without letting the form
	// layout place it alongside the canvas.
	_ = mw.Children().Remove(d.edit)
	style := uint32(win.GetWindowLong(d.edit.Handle(), win.GWL_STYLE))
	win.SetWindowLong(d.edit.Handle(), win.GWL_STYLE, int32((style&^win.WS_POPUP)|win.WS_CHILD))
	win.SetParent(d.edit.Handle(), d.main.widget.Handle())
	if err = installEditHost(d); err != nil {
		return err
	}
	defer d.edit.Dispose()
	defer func() {
		if d.editBrush != 0 {
			win.DeleteObject(win.HGDIOBJ(d.editBrush))
		}
		editHost = nil
	}()
	d.edit.KeyDown().Attach(func(k walk.Key) {
		if k == walk.KeyEscape {
			_ = d.main.widget.SetFocus()
			d.m.GoPage("home")
		}
	})
	d.edit.TextChanged().Attach(func() {
		d.queueEditSearch()
	})
	d.setupTray()
	instance.Listen(func() {
		mw.Synchronize(func() {
			if !d.exiting {
				mw.Show()
				_ = mw.Activate()
			}
		})
	})
	defer instance.StopListening()
	log.Print("surface and tray created")
	mw.Closing().Attach(func(cancel *bool, _ walk.CloseReason) { d.handleMainClosing(cancel) })
	if _, err = os.Stat(filepath.Join(root, "intro-complete")); os.IsNotExist(err) {
		d.m.Page = "intro"
	} else {
		d.showNewChangelog()
	}
	d.refresh()
	d.m.Scan()
	if len(os.Args) == 3 && os.Args[1] == "--play-artist" && strings.TrimSpace(os.Args[2]) != "" {
		d.m.AutoPlayArtist = strings.TrimSpace(os.Args[2])
		d.m.OpenArtist(d.m.AutoPlayArtist)
	}
	log.Print("entering message loop")
	d.initAudio()
	d.checkUpdates()
	go d.animate()
	mw.Show()
	if d.m.Settings.SnapshotPreferences().UISounds {
		d.sounds.play("welcome")
	}
	_ = d.main.widget.SetFocus()
	mw.Run()
	log.Print("message loop ended")
	d.beginExit()
	d.shutdown()
	return nil
}

func (d *desktop) handleMainClosing(cancel *bool) {
	// Closing the main window keeps the player available in the tray.
	// The tray's Exit command is the explicit way to quit.
	if !d.exiting && d.m != nil && d.m.Settings.SnapshotPreferences().HideToTrayOnClose {
		*cancel = true
		if d.tray == nil || !d.tray.Visible() {
			d.setupTray()
		}
		if d.tray != nil && d.tray.Visible() {
			d.main.window.Hide()
		} else {
			// Keep the window recoverable if Explorer cannot show the icon.
			log.Print("tray unavailable; minimizing instead of closing")
			win.ShowWindow(d.main.window.Handle(), win.SW_MINIMIZE)
		}
		return
	}
	d.beginExit()
	d.startShutdown()
}

func (d *desktop) beginExit() {
	d.exiting = true
	d.exitGuard.Start()
}

// The tray's Exit command uses the same shutdown path as closing the last window.
func (d *desktop) quit() {
	if d.exiting {
		return
	}
	d.beginExit()
	d.main.window.Hide()
	// Let the tray command return before destroying windows or releasing
	// resources. A synchronous WM_CLOSE here can re-enter the tray menu loop.
	if win.PostMessage(d.main.window.Handle(), win.WM_CLOSE, 0, 0) == 0 {
		d.startShutdown()
		win.PostQuitMessage(0)
	}
}

func (d *desktop) initSurface(s *surface) error {
	w, err := walk.NewCustomWidget(s.window, win.WS_TABSTOP|win.WS_CLIPCHILDREN, func(c *walk.Canvas, update walk.Rectangle) error {
		if d.r == nil {
			return nil
		}
		v := s.view
		pos, dur := d.m.Position, d.m.Duration
		if d.seekDragging {
			pos = d.pendingSeek * dur
		}
		if tr := d.drawer; !s.mini && tr != nil && s.view.Page == "lyrics" {
			offset := ui.DrawerOffset(tr.from, tr.to, time.Since(tr.started))
			base, panel := ui.DrawerPaintScenes(s.scene, offset, v)
			d.r.Paint(c, base, update, "", s.palette, d.m.Levels, v.Playing && !v.Loading, d.phase, d.qrPayload, pos, dur)
			d.r.Paint(c, panel, update, "", s.palette, d.m.Levels, v.Playing && !v.Loading, d.phase, d.qrPayload, pos, dur)
		} else if tr := d.transition; !s.mini && tr != nil {
			expansion := ui.PlayerExpansion(time.Since(tr.started), tr.opening)
			under, foreground, ok := ui.PlayerMorphScenes(tr.base, tr.foreground, expansion)
			if !ok {
				under = tr.base
				foreground = ui.SlideScene(tr.foreground, ui.SlideOffset(s.scene.Height, time.Since(tr.started), tr.opening))
			}
			d.r.Paint(c, under, update, "", s.palette, d.m.Levels, v.Playing && !v.Loading, d.phase, d.qrPayload, pos, dur)
			d.r.Paint(c, foreground, update, "", s.palette, d.m.Levels, v.Playing && !v.Loading, d.phase, d.qrPayload, pos, dur)
		} else {
			d.r.Paint(c, s.scene, update, s.hover, s.palette, d.m.Levels, v.Playing && !v.Loading, d.phase, d.qrPayload, pos, dur)
		}
		if s.focus > 0 {
			var focus int
			for i, e := range s.scene.Items {
				if s.scene.Focusable(i) {
					focus++
					if focus == s.focus {
						p := s.palette
						d.r.Fill(c, ui.Rect{X: e.Box.X, Y: e.Box.Y, W: e.Box.W, H: 2}, p["accent"], 0)
						break
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.widget = w
	w.SetPaintMode(walk.PaintBuffered)
	w.SetInvalidatesOnResize(true)
	resize := func() {
		if s.mini {
			d.refreshSurface(s)
		} else {
			// Recenter the active lyric after the number of visible rows changes.
			if d.m != nil && d.m.Page == "lyrics" {
				d.lastLyricIndex = -1
			}
			d.refresh()
		}
	}
	w.SizeChanged().Attach(resize)
	w.MouseDown().Attach(func(x, y int, b walk.MouseButton) {
		if b != walk.LeftButton {
			return
		}
		if !s.mini && d.drawer != nil {
			return
		}
		_ = w.SetFocus()
		physicalX, physicalY := x, y
		x, y = d.logical(w, x, y)
		action, box := s.scene.Hit(x, y)
		if s.mini && action == "" {
			d.beginMiniDrag(s, physicalX, physicalY)
			return
		}
		// Freeze auto-scroll between mouse down and up so a timed line
		// cannot move out from under the pointer during a click.
		if strings.HasPrefix(action, "lyric-seek:") {
			d.lyricHold = time.Now().Add(8 * time.Second)
		}
		s.pressed = action
		s.focus = 0
		if action == "seek" || action == "volume" {
			s.drag = action
			s.active = box
			win.SetCapture(w.Handle())
			d.slide(action, box, x)
		}
	})
	w.MouseMove().Attach(func(x, y int, b walk.MouseButton) {
		if s.miniResize != nil {
			d.resizeMini(s, x, y)
			return
		}
		if s.drag == "" {
			x, y = d.logical(w, x, y)
			action, _ := s.scene.Hit(x, y)
			if action != s.hover {
				s.hover = action
				_ = w.Invalidate()
			}
			return
		}
		x, _ = d.logical(w, x, y)
		d.slide(s.drag, s.active, x)
	})
	w.MouseUp().Attach(func(x, y int, b walk.MouseButton) {
		if b != walk.LeftButton {
			return
		}
		if s.miniResize != nil {
			// Mouse-move messages may be coalesced during a fast drag.
			d.resizeMini(s, x, y)
			s.miniResize = nil
			win.ReleaseCapture()
			return
		}
		x, y = d.logical(w, x, y)
		if s.drag != "" {
			d.slide(s.drag, s.active, x)
			if s.drag == "seek" {
				d.seekDragging = false
				d.m.Seek(d.pendingSeek)
				d.invalidateSliders("seek", 0)
			} else if s.drag == "volume" {
				d.m.SaveVolume()
			}
			s.drag = ""
			win.ReleaseCapture()
			return
		}
		action, _ := s.scene.Hit(x, y)
		if action != "" && action == s.pressed {
			d.surfaceAction(s, action)
		}
		s.pressed = ""
	})
	w.MouseWheel().Attach(func(x, y int, b walk.MouseButton) {
		if s.mini {
			return
		}
		delta := walk.MouseWheelEventDelta(b)
		if delta == 0 {
			return
		}
		point := win.POINT{X: int32(x), Y: int32(y)}
		win.ScreenToClient(w.Handle(), &point)
		x, y = int(point.X), int(point.Y)
		x, y = d.logical(w, x, y)
		if d.m.Page == "lyrics" {
			if d.drawer != nil {
				return
			}
			if !s.scene.DrawerBounds.Has(x, y) {
				step := ui.WheelScrollStep(delta, s.scene.BasePixelScroll)
				if s.scene.BasePixelScroll && !s.scene.BaseScrollArea.Has(x, y) {
					return
				}
				page := d.m.PreviousPage
				offset := d.m.PageScroll[page]
				if delta > 0 {
					offset -= step
				} else {
					offset += step
				}
				d.m.PageScroll[page] = min(max(0, offset), s.scene.BaseMaxScroll)
				d.refresh()
				return
			}
			if !s.scene.ScrollArea.Has(x, y) {
				return
			}
			d.lyricHold = time.Now().Add(8 * time.Second)
			d.lastLyricIndex = -1
		}
		step := ui.WheelScrollStep(delta, s.scene.PixelScroll)
		if s.scene.PixelScroll {
			if !s.scene.ScrollArea.Has(x, y) {
				return
			}
		}
		if delta > 0 {
			d.m.Scroll = max(0, d.m.Scroll-step)
		} else {
			d.m.Scroll = min(s.scene.MaxScroll, d.m.Scroll+step)
		}
		d.refresh()
	})
	w.KeyDown().Attach(func(k walk.Key) {
		switch k {
		case walk.KeyEscape:
			if !s.mini {
				d.action("back")
			}
		case walk.KeySpace:
			d.m.Toggle()
		case walk.KeyLeft:
			if d.m.Duration > 0 {
				d.m.Seek((d.m.Position - 5) / d.m.Duration)
			}
		case walk.KeyRight:
			if d.m.Duration > 0 {
				d.m.Seek((d.m.Position + 5) / d.m.Duration)
			}
		case walk.KeyF11:
			if !s.mini {
				fullscreen := !s.window.Fullscreen()
				if err := s.window.SetFullscreen(fullscreen); err == nil && d.caption != nil {
					d.caption.SetVisible(!fullscreen)
					if !fullscreen {
						windowframe.RemoveCaption(s.window.Handle())
					}
				}
			}
		case walk.KeyTab:
			n := 0
			for i := range s.scene.Items {
				if s.scene.Focusable(i) {
					n++
				}
			}
			if n > 0 {
				s.focus = s.focus%n + 1
				_ = w.Invalidate()
			}
		case walk.KeyReturn:
			n := 0
			for i, e := range s.scene.Items {
				if s.scene.Focusable(i) {
					n++
					if n == s.focus {
						d.surfaceAction(s, e.Action)
						break
					}
				}
			}
		}
	})
	resize()
	return nil
}

func setFillLayout(w *walk.MainWindow) error {
	l := &fillLayout{BoxLayout: walk.NewVBoxLayout()}
	if err := l.SetMargins(walk.Margins{}); err != nil {
		return err
	}
	if err := l.SetSpacing(0); err != nil {
		return err
	}
	return w.SetLayout(l)
}

// Keep the initial window inside the monitor's work area, including its frame.
func fitWindow(w *walk.MainWindow) {
	monitor := win.MonitorFromWindow(w.Handle(), win.MONITOR_DEFAULTTONEAREST)
	info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
	if monitor == 0 || !win.GetMonitorInfo(monitor, &info) {
		return
	}
	area := info.RcWork
	bounds := w.BoundsPixels()
	margin := max(8, 12*w.DPI()/96)
	aw, ah := int(area.Right-area.Left)-2*margin, int(area.Bottom-area.Top)-2*margin
	if aw <= 0 || ah <= 0 {
		return
	}
	width, height := min(bounds.Width, aw), min(bounds.Height, ah)
	_ = w.SetBoundsPixels(walk.Rectangle{
		X:     int(area.Left) + (int(area.Right-area.Left)-width)/2,
		Y:     int(area.Top) + (int(area.Bottom-area.Top)-height)/2,
		Width: width, Height: height,
	})
}

func (d *desktop) logical(w *walk.CustomWidget, x, y int) (int, int) {
	dpi := w.DPI()
	if dpi <= 0 {
		dpi = 96
	}
	return x * 96 / dpi, y * 96 / dpi
}
func (d *desktop) view(mini bool) ui.View {
	m := d.m
	if m == nil {
		return ui.View{}
	}
	cfg := m.Settings.SnapshotPreferences()
	state := m.Queue.Status()
	current, ok := m.Current()
	if ok {
		current.Liked = model.Contains(cfg.LikedTrackIDs, current.ID)
	}
	page := m.Page
	if mini {
		page = "mini"
	}
	v := ui.View{Page: page, Lang: cfg.Language, Theme: cfg.Theme, Query: m.Query, Notice: m.Notice, Artist: m.Artist, Profile: cfg.ProfileName, Tracks: m.Tracks, Current: current, HasCurrent: ok, Playing: state.IsPlaying, Loading: m.Loading, Searching: m.Searching || m.SearchIndexPending || m.SearchRankPending, Scanning: m.Scanning, Ranking: m.RankPending, Wave: m.Wave, Position: m.Position, Duration: m.Duration, Volume: state.Volume, Levels: m.Levels, Scroll: m.Scroll, LyricLoading: m.LyricLoading, Intro: d.intro, Qr: d.qrCode, Outputs: d.outputs}
	if page == "lyrics" {
		v.LyricLines = m.LyricLines
		v.OverlayPage = m.PreviousPage
		v.OverlayScroll = m.PageScroll[m.PreviousPage]
		v.LyricTitle, v.LyricArtist = domain.TrackSearchTitle(m.LyricTrack.Title), m.LyricTrack.Artist
		if m.Lyric != nil {
			v.LyricSource = m.Lyric.Source
		}
		v.LyricFollows = ok && current.ID == m.LyricTrack.ID
	}
	if d.seekDragging {
		v.Position = d.pendingSeek * m.Duration
	}
	if d.outputSwitch != nil {
		v.SelectedOutput = d.outputSwitch.Selected()
	}
	contentPage := page
	if page == "lyrics" {
		contentPage = m.PreviousPage
	}
	if contentPage == "favorite-artists" {
		v.FavoriteArtists = m.FavoriteArtists
	}
	if contentPage == "artist" {
		v.ArtistRating = cfg.ArtistRatings[strings.ToLower(strings.TrimSpace(m.Artist))]
	}
	if contentPage == "outputs" && d.audioEnabled {
		if d.audioInit || d.outputSwitch != nil && d.outputSwitch.Busy() {
			v.OutputStatus = localize.Translate("loading", cfg.Language)
		} else if m.Audio == nil || d.outputSwitch != nil && !d.outputSwitch.Ready() {
			v.OutputStatus = localize.Translate("audioUnavailable", cfg.Language)
		}
	}
	v.Tray = cfg.HideToTrayOnClose
	v.Animations = cfg.Animations
	v.UISounds = cfg.UISounds
	v.QRPart, v.QRParts, v.QRLegacy = d.qrIndex+1, len(d.qrFrames), d.qrLegacy
	v.QRCanLegacy = len(d.qrFull) > 0 && len(d.qrFull) <= 2331
	if contentPage == "profile" {
		signals := m.ProfileSignals(cfg)
		v.ProfileLanguages = model.LanguageStats(signals.LanguagePlays, cfg.Language)
		v.ProfileArtists = model.ProfileStats(signals.ArtistPlays)
		v.ProfileGenres = model.ProfileStats(signals.GenrePlays)
		for _, count := range signals.TrackPlays {
			if count > 0 {
				v.ProfilePlays += count
				v.ProfileTracks++
			}
		}
	}
	switch contentPage {
	case "changelog":
		v.InfoLines = append([]string{caolis.Version()}, updater.Lines(releaseinfo.Notes(caolis.Changelog, caolis.Version(), cfg.Language))...)
	case "updates":
		v.AppVersion, v.UpdateStatus, v.UpdateBusy = caolis.Version(), d.updateStatus, d.updateBusy
		v.UpdateAvailable = d.updateRelease != nil
		v.UpdateInstallable = d.updateRelease != nil && d.updateRelease.WindowsInstaller != nil
		if d.updateRelease != nil {
			if !d.updateBusy && d.updateStatus == "" {
				v.UpdateStatus = localize.Translate("updateAvailable", cfg.Language) + " " + d.updateRelease.Version
			}
			v.InfoLines = updater.Lines(d.updateRelease.Notes)
		}
	case "statistics":
		v.InfoLines = model.StatisticsLines(m.Stats.MonthlySummaries(), cfg.Language)
	case "why":
		v.InfoLines = m.Explanation
	}
	if contentPage == "artist" && m.ArtistLoading {
		v.ArtistLoading = true
	}
	v.QuickActions = cfg.QuickActions
	v.Recommend = cfg.KeepRecommendations
	v.Autoplay = cfg.Autoplay
	v.Shuffle = state.Shuffle
	v.Repeat = state.Repeat
	if contentPage == "artist" && m.ArtistInfo == nil {
		if m.ArtistInfoLoading {
			v.ArtistSummary = localize.Translate("loading", cfg.Language)
		} else {
			v.ArtistSummary = localize.Translate("noArtistInfo", cfg.Language)
		}
	}
	if m.ArtistInfo != nil {
		v.ArtistSummary = m.ArtistInfo.Summary
		v.ArtistURL = m.ArtistInfo.PageURL
	}
	return v
}
func (d *desktop) refreshSurface(s *surface) {
	if s == nil || s.widget == nil || d.m == nil {
		return
	}
	b := s.widget.ClientBounds()
	oldPage, oldScene := s.view.Page, s.scene
	s.view = d.view(s.mini)
	if !s.mini {
		if s.view.Page == "lyrics" && len(s.view.LyricLines) > 0 && b.Width >= 100 {
			width := ui.LyricsDrawerBounds(b.Width, b.Height).W - 40
			d.lyricLayout.Prepare(d.m.LyricID, width, s.view.LyricLines)
			s.view.WrappedLyrics, s.view.LyricStarts = d.lyricLayout.Rows, d.lyricLayout.Starts
			s.view.LyricsWrapped = true
		} else if s.view.Page != "lyrics" {
			d.lyricLayout = ui.LyricLayoutCache{}
		}
	}
	s.palette = colorscheme.Colors(s.view.Theme)
	s.scene = ui.BuildScene(s.view, b.Width, b.Height)
	if !s.mini && oldPage != "" && oldPage != s.view.Page && oldScene.Width == s.scene.Width && oldScene.Height == s.scene.Height {
		if s.view.Page == "lyrics" && d.animationsEnabled() {
			d.transition = nil
			tr := &lyricsDrawerTransition{started: time.Now(), from: s.scene.DrawerBounds.W, to: 0}
			d.drawer = tr
			d.animateLyricsDrawer(tr)
		} else if oldPage != "lyrics" && s.view.Page != "lyrics" && (oldPage == "full" || s.view.Page == "full") && d.animationsEnabled() {
			d.drawer = nil
			tr := &playerTransition{started: time.Now(), opening: s.view.Page == "full"}
			if tr.opening {
				tr.base, tr.foreground = oldScene, s.scene
			} else {
				tr.base, tr.foreground = s.scene, oldScene
			}
			d.transition = tr
			d.animatePlayerTransition(tr)
		} else {
			d.transition = nil
			d.drawer = nil
		}
	} else if !s.mini && d.transition != nil {
		// Keep the destination current when playback or artwork changes mid-slide.
		if d.transition.opening {
			d.transition.foreground = s.scene
		} else {
			d.transition.base = s.scene
		}
	}
	if !s.mini {
		d.m.Scroll = min(max(0, d.m.Scroll), s.scene.MaxScroll)
	}
	_ = s.widget.Invalidate()
}

func (d *desktop) animateLyricsDrawer(tr *lyricsDrawerTransition) {
	time.AfterFunc(16*time.Millisecond, func() {
		if d.main == nil {
			return
		}
		d.main.window.Synchronize(func() {
			if d.exiting || d.drawer != tr {
				return
			}
			if time.Since(tr.started) >= ui.DrawerTransitionDuration {
				d.drawer = nil
				if tr.closing && d.m.Page == "lyrics" {
					d.m.GoPage("back")
					return
				}
				d.refresh()
			} else {
				d.animateLyricsDrawer(tr)
			}
			_ = d.main.widget.Invalidate()
		})
	})
}

func (d *desktop) closeLyricsDrawer() {
	if d.m.Page != "lyrics" || d.drawer != nil && d.drawer.closing {
		return
	}
	if !d.animationsEnabled() || d.main == nil || d.main.scene.DrawerBounds.W <= 0 {
		d.drawer = nil
		d.m.GoPage("back")
		return
	}
	from := 0
	if tr := d.drawer; tr != nil {
		from = ui.DrawerOffset(tr.from, tr.to, time.Since(tr.started))
	}
	tr := &lyricsDrawerTransition{started: time.Now(), from: from, to: d.main.scene.DrawerBounds.W, closing: true}
	d.drawer = tr
	d.animateLyricsDrawer(tr)
}

func (d *desktop) animatePlayerTransition(tr *playerTransition) {
	time.AfterFunc(16*time.Millisecond, func() {
		if d.main == nil {
			return
		}
		d.main.window.Synchronize(func() {
			if d.exiting || d.transition != tr {
				return
			}
			if time.Since(tr.started) >= ui.PlayerTransitionDuration {
				d.transition = nil
				d.refresh()
			} else {
				d.animatePlayerTransition(tr)
			}
			_ = d.main.widget.Invalidate()
		})
	})
}
func (d *desktop) refresh() {
	if d.m == nil || d.main == nil || d.main.widget == nil {
		return
	}
	theme := d.m.Settings.SnapshotPreferences().Theme
	if !d.captionSet || d.captionTheme != theme {
		if d.caption != nil {
			_ = d.caption.Invalidate()
		} else {
			windowframe.ApplyTheme(d.main.window.Handle(), theme)
		}
		d.captionTheme, d.captionSet = theme, true
	}
	d.refreshSurface(d.main)
	// Position an opened lyrics view even when playback is paused.
	if d.followLyrics(time.Now()) {
		d.refreshSurface(d.main)
	}
	d.refreshSurface(d.mini)
	d.updateTrayLanguage()
	d.playbackActive.Store(d.main.view.Playing && !d.main.view.Loading)
	d.ambientEnabled.Store(d.animationsEnabled())
	if d.edit != nil {
		b := d.main.scene.Search
		visible := b.W > 0 && b.H > 0 && d.transition == nil && d.drawer == nil
		if visible {
			cfg := d.m.Settings.SnapshotPreferences()
			if b != d.editRect {
				_ = d.edit.SetBounds(ui.Wr(b))
				d.editRect = b
			}
			if cfg.Language != d.editLanguage {
				_ = d.edit.SetCueBanner(localize.Translate("searchHint", cfg.Language))
				d.editLanguage = cfg.Language
			}
			if cfg.Theme != d.editTheme || d.editBrush == 0 {
				if d.editBrush != 0 {
					win.DeleteObject(win.HGDIOBJ(d.editBrush))
				}
				p := colorscheme.Colors(cfg.Theme)
				lb := win.LOGBRUSH{LbStyle: win.BS_SOLID, LbColor: win.COLORREF(p["surface2"])}
				d.editBrush = win.CreateBrushIndirect(&lb)
				d.editTheme = cfg.Theme
				_ = d.edit.Invalidate()
			}
		}
		if d.edit.Visible() != visible {
			d.edit.SetVisible(visible)
		}
	}
}
func (d *desktop) invalidate() {
	if d.main != nil && d.main.widget != nil {
		_ = d.main.widget.Invalidate()
	}
	if d.mini != nil && d.mini.widget != nil {
		_ = d.mini.widget.Invalidate()
	}
}

func (d *desktop) invalidateMotion() {
	if d.main == nil || d.main.widget == nil {
		return
	}
	dpi := max(96, d.main.widget.DPI())
	for _, e := range d.main.scene.Items {
		// The home wave also moves while idle. During playback its PCM
		// updates are handled by invalidatePlayback instead.
		if e.Kind != "record" {
			continue
		}
		b := e.Box
		r := win.RECT{Left: int32(b.X * dpi / 96), Top: int32(b.Y * dpi / 96), Right: int32((b.X + b.W) * dpi / 96), Bottom: int32((b.Y + b.H) * dpi / 96)}
		win.InvalidateRect(d.main.widget.Handle(), &r, false)
	}
}

func (d *desktop) invalidatePlayback(before, beforeDuration float64, levelsChanged bool) {
	for _, s := range []*surface{d.main, d.mini} {
		if s == nil || s.widget == nil {
			continue
		}
		dpi := max(96, s.widget.DPI())
		for _, e := range s.scene.Items {
			// Windows combines invalid rectangles into one bounding rectangle.
			// Only repaint regions whose displayed value actually changed.
			dirty := e.Kind == "wave" && levelsChanged
			if e.Kind == "seekbar" {
				dirty = beforeDuration != d.m.Duration ||
					ui.SeekPixel(before, beforeDuration, e.Box.W) != ui.SeekPixel(d.m.Position, d.m.Duration, e.Box.W)
			}
			if e.Kind == "time" && e.Text == "elapsed" {
				dirty = int(before) != int(d.m.Position)
			}
			if e.Kind == "lyric-line" {
				dirty = ui.LyricVisualStep(e, before) != ui.LyricVisualStep(e, d.m.Position)
			}
			if !dirty {
				continue
			}
			b := e.Box
			if e.Kind == "seekbar" {
				// Include the thumb at both endpoints and fractional-DPI edges.
				b = ui.Rect{X: b.X - 6, Y: b.Y - 4, W: b.W + 12, H: b.H + 8}
			}
			r := win.RECT{Left: int32(b.X * dpi / 96), Top: int32(b.Y * dpi / 96), Right: int32((b.X + b.W) * dpi / 96), Bottom: int32((b.Y + b.H) * dpi / 96)}
			win.InvalidateRect(s.widget.Handle(), &r, false)
		}
	}
}

func (d *desktop) followLyrics(now time.Time) bool {
	m := d.m
	if m.Page != "lyrics" || len(m.LyricLines) == 0 {
		return false
	}
	current, ok := m.Current()
	if !ok || current.ID != m.LyricTrack.ID || m.LyricLines[0].At < 0 {
		return false
	}
	if d.lastLyricID != m.LyricID {
		d.lastLyricID, d.lastLyricIndex = m.LyricID, -1
		d.lyricHold = time.Time{}
	}
	if now.Before(d.lyricHold) {
		return false
	}
	index := sort.Search(len(m.LyricLines), func(i int) bool { return m.LyricLines[i].At > m.Position }) - 1
	if index < 0 || index == d.lastLyricIndex {
		return false
	}
	if index >= len(d.main.scene.LyricRows) {
		return false
	}
	d.lastLyricIndex = index
	row := d.main.scene.LyricRows[index]
	b := d.main.scene.ScrollArea
	visible := max(1, b.H/34)
	next := min(d.main.scene.MaxScroll, max(0, row-visible/2))
	if next == m.Scroll {
		return true
	}
	m.Scroll = next
	return true
}

// Opening a driver can block. Retry after a device is connected without
// blocking the interface. The isolated visual QA surface never enables audio.
func (d *desktop) initAudio() {
	if !d.audioEnabled || d.audioInit || d.m.Audio != nil || d.exiting {
		return
	}
	first := d.lastAudioInit.IsZero()
	d.audioInit, d.lastAudioInit = true, time.Now()
	go func() {
		audio, err := model.NewAudioOutput()
		select {
		case <-d.stop:
			if audio != nil {
				audio.Close()
			}
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				if audio != nil {
					go audio.Close()
				}
				return
			}
			d.audioInit = false
			if err != nil {
				log.Printf("audio output: %v", err)
				if first || d.m.Page == "outputs" {
					d.m.Notice = localize.Translate("audioUnavailable", d.m.Settings.SnapshotPreferences().Language)
				}
			} else {
				d.m.Audio = audio
				d.outputSwitch = outputswitch.New(audio.SelectDevice, d.main.window.Synchronize, func(err error) {
					if err != nil {
						d.outputRetry = time.Now().Add(30 * time.Second)
						if d.m.Page == "outputs" {
							d.m.Fail(err)
						} else {
							log.Printf("switch audio output: %v", err)
						}
					} else {
						d.outputRetry = time.Time{}
					}
					d.refresh()
				})
				d.refreshOutputs()
			}
			d.refresh()
		})
	}()
}

// Enumerate outside the UI thread, then restore a previously selected device
// when it becomes available again. The system default remains the fallback.
func (d *desktop) refreshOutputs() {
	if d.m.Audio == nil || d.outputBusy || d.exiting {
		return
	}
	d.outputBusy = true
	d.lastOutputCheck = time.Now()
	audio := d.m.Audio
	go func() {
		devices, err := audio.Devices()
		select {
		case <-d.stop:
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				return
			}
			d.outputBusy = false
			if err != nil {
				if d.m.Page == "outputs" {
					d.m.Fail(err)
				}
				return
			}
			changed := !slices.Equal(d.outputs, devices)
			d.outputs = devices
			defaultID := ""
			for _, device := range devices {
				if device.Default {
					defaultID = device.ID
					break
				}
			}
			if d.seenOutputs && defaultID != d.defaultOutputID {
				d.defaultChanged = true
			}
			d.seenOutputs, d.defaultOutputID = true, defaultID
			if d.outputSwitch != nil && !time.Now().Before(d.outputRetry) {
				target := AvailableOutput(d.outputDesired, devices)
				d.outputSwitch.Request(target)
				if d.defaultChanged && !d.outputSwitch.Busy() {
					if target == "" {
						d.outputSwitch.ReopenDefault()
					}
					d.defaultChanged = false
				}
			}
			if changed {
				d.refresh()
			}
		})
	}()
}

func AvailableOutput(desired string, devices []audiodevice.Device) string {
	for _, d := range devices {
		if d.ID == desired {
			return desired
		}
	}
	return ""
}

func (d *desktop) animate() {
	t := time.NewTicker(20 * time.Millisecond)
	defer t.Stop()
	outputs := time.NewTicker(750 * time.Millisecond)
	defer outputs.Stop()
	updates := time.NewTicker(updateInterval)
	defer updates.Stop()
	for {
		select {
		case <-d.stop:
			return
		case <-updates.C:
			d.main.window.Synchronize(d.checkUpdates)
		case <-outputs.C:
			d.main.window.Synchronize(func() {
				if !d.exiting {
					d.ambientEnabled.Store(d.animationsEnabled())
				}
				if !d.exiting && d.audioEnabled && d.m.Audio == nil && time.Since(d.lastAudioInit) >= 30*time.Second {
					d.initAudio()
				}
				if !d.exiting && (d.audioEnabled || d.m.Page == "outputs") {
					d.refreshOutputs()
				}
			})
		case <-t.C:
			if !d.playbackActive.Load() && (!d.ambientEnabled.Load() || !win.IsWindowVisible(d.main.window.Handle()) || win.IsIconic(d.main.window.Handle())) {
				continue
			}
			d.frames.post(d.main.window.Synchronize, func() {
				if d.exiting {
					return
				}
				now := time.Now()
				if d.ambientEnabled.Load() && win.IsWindowVisible(d.main.window.Handle()) && !win.IsIconic(d.main.window.Handle()) {
					d.phase = float64(now.UnixMilli()%(6000)) / 6000 * 2 * math.Pi
					d.invalidateMotion()
				}
				if !d.playbackActive.Load() {
					return
				}
				before := d.m.Position
				beforeDuration := d.m.Duration
				beforeLevels := d.m.Levels
				d.m.Tick()
				playing := d.main.view.Playing
				if d.followLyrics(now) {
					d.refresh()
				}
				if playing {
					d.invalidatePlayback(before, beforeDuration, beforeLevels != d.m.Levels)
				}
				if now.Sub(d.lastSave) > 5*time.Second && before != d.m.Position {
					if t, ok := d.m.Current(); ok {
						d.m.SavePosition(t.ID, d.m.Position)
					}
					d.lastSave = now
				}
			})
		}
	}
}

// startShutdown runs on the UI thread. Disk drains and driver teardown run
// independently after the final state has been captured.
func (d *desktop) startShutdown() <-chan struct{} {
	if d.shutdownDone != nil {
		return d.shutdownDone
	}
	d.shutdownDone = make(chan struct{})
	close(d.stop)
	log.Print("shutdown started")
	d.m.Closing = true
	d.m.CancelUnknown()
	d.m.RefreshPrefetch()
	d.playbackActive.Store(false)
	if d.m.Audio != nil {
		d.m.Audio.Silence()
	}
	if d.tray != nil {
		_ = d.tray.Dispose()
		d.tray = nil
	}
	if d.mini != nil {
		d.mini.window.Dispose()
		d.mini = nil
	}
	if d.outputSwitch != nil {
		d.outputSwitch.Close()
	}
	if d.m.LoadCancel != nil {
		d.m.LoadCancel()
	}
	if d.m.SearchCancel != nil {
		d.m.SearchCancel()
	}
	if d.m.LyricCancel != nil {
		d.m.LyricCancel()
	}
	if d.m.ArtistCancel != nil {
		d.m.ArtistCancel()
	}
	if d.m.DiscoveryCancel != nil {
		d.m.DiscoveryCancel()
	}
	if d.m.ScanCancel != nil {
		d.m.ScanCancel()
	}
	d.m.Save()
	m, done := d.m, d.shutdownDone
	go func() {
		defer close(done)
		if m.SessionWriter != nil {
			m.SessionWriter.Close()
		}
		if m.StatsWriter != nil {
			m.StatsWriter.Close()
		}
		if m.SettingsWriter != nil {
			m.SettingsWriter.Close()
		}
		if m.Audio != nil {
			m.Audio.Close()
		}
		log.Print("shutdown resources released")
	}()
	return done
}

// Called after the message loop has ended, while the exit watchdog is active.
func (d *desktop) shutdown() {
	<-d.startShutdown()
}

func (d *desktop) findArt(id string) (ui.ArtData, bool) {
	var t domain.Track
	var ok bool
	if id == "artist:"+d.m.Artist && d.m.ArtistInfo != nil {
		return ui.ArtData{Url: d.m.ArtistInfo.ArtworkURL}, true
	}
	if t, ok = d.m.Local.Get(id); !ok {
		for _, list := range [][]domain.Track{d.m.Tracks, d.m.Results} {
			for _, x := range list {
				if x.ID == id {
					t, ok = x, true
					break
				}
			}
			if ok {
				break
			}
		}
	}
	if !ok {
		if x, yes := d.m.Current(); yes && x.ID == id {
			t, ok = x, true
		}
	}
	if !ok {
		return ui.ArtData{}, false
	}
	art := ui.ArtData{Data: t.Artwork, Path: t.ArtworkPath, Url: t.ArtworkURL, Title: t.Title, Artist: t.Artist, Album: t.Album}
	if t.ArtworkType != "" && t.Path != "" {
		art.Embedded = t.Path
	}
	return art, true
}

func (d *desktop) setupTray() {
	if d.icon == nil {
		log.Print("tray: application icon unavailable")
		return
	}
	n, err := walk.NewNotifyIcon(d.main.window)
	if err != nil {
		log.Printf("create tray icon: %v", err)
		return
	}
	if err = n.SetIcon(d.icon); err != nil {
		log.Printf("set tray icon: %v", err)
		_ = n.Dispose()
		return
	}
	_ = n.SetToolTip("Caolis")
	if err = n.SetVisible(true); err != nil {
		log.Printf("show tray icon: %v", err)
		_ = n.Dispose()
		return
	}
	d.tray = n
	n.MouseUp().Attach(func(x, y int, b walk.MouseButton) {
		if b == walk.LeftButton {
			d.toggleMini()
		}
	})
	for _, run := range []func(){func() { d.main.window.Show(); _ = d.main.window.Activate() }, d.toggleMini, d.m.Toggle, func() { d.m.Step(false) }, d.quit} {
		action := walk.NewAction()
		action.Triggered().Attach(run)
		_ = n.ContextMenu().Actions().Add(action)
		d.trayActions = append(d.trayActions, action)
	}
	d.updateTrayLanguage()
}

func (d *desktop) updateTrayLanguage() {
	if d.m == nil || len(d.trayActions) == 0 {
		return
	}
	lang := d.m.Settings.SnapshotPreferences().Language
	if d.trayLanguage == lang {
		return
	}
	for i, key := range []string{"", "trayMini", "trayToggle", "trayNext", "trayExit"} {
		if i >= len(d.trayActions) {
			break
		}
		label := "Caolis"
		if key != "" {
			label = localize.Translate(key, lang)
		}
		_ = d.trayActions[i].SetText(label)
	}
	d.trayLanguage = lang
	if d.mini != nil {
		_ = d.mini.window.SetTitle("Caolis · " + localize.Translate("mini", lang))
	}
}

func (d *desktop) toggleMini() {
	if d.mini == nil {
		w, err := walk.NewMainWindow()
		if err != nil {
			d.m.Fail(err)
			return
		}
		_ = w.SetTitle("Caolis · " + localize.Translate("mini", d.m.Settings.SnapshotPreferences().Language))
		win.SetMenu(w.Handle(), 0)
		w.StatusBar().SetVisible(false)
		w.SetToolBar(nil)
		miniwindow.Configure(w)
		if err = setFillLayout(w); err != nil {
			w.Dispose()
			d.m.Fail(err)
			return
		}
		_ = w.SetClientSize(walk.Size{Width: 340, Height: 184})
		_ = w.SetMinMaxSize(walk.Size{Width: 300, Height: 180}, walk.Size{Width: 500, Height: 250})
		miniwindow.Place(w.Handle(), d.main.window.Handle(), d.main.window.DPI())
		if d.icon != nil {
			_ = w.SetIcon(d.icon)
		}
		d.mini = &surface{window: w, mini: true}
		if err = d.initSurface(d.mini); err != nil {
			w.Dispose()
			d.mini = nil
			d.m.Fail(err)
			return
		}
		shape := func() { miniwindow.Shape(w.Handle(), max(96, d.mini.widget.DPI())) }
		w.SizeChanged().Attach(shape)
		shape()
		w.Closing().Attach(func(cancel *bool, _ walk.CloseReason) { *cancel = true; w.Hide() })
	}
	if d.mini.window.Visible() {
		d.mini.window.Hide()
	} else {
		d.refreshSurface(d.mini)
		d.mini.window.Show()
		miniwindow.KeepOnTop(d.mini.window.Handle())
	}
}
func (d *desktop) slide(action string, r ui.Rect, x int) {
	f := max(0, min(1, float64(x-r.X)/float64(max(1, r.W))))
	if action == "seek" {
		d.seekDragging = true
		d.pendingSeek = f
		d.invalidateSliders("seek", f)
	} else if action == "volume" {
		d.m.SetVolume(f)
		d.invalidateSliders("volume", f)
	}
}

// Repaint only the controls being dragged. Layout and library data stay intact.
func (d *desktop) invalidateSliders(action string, value float64) {
	for _, s := range []*surface{d.main, d.mini} {
		if s == nil || s.widget == nil {
			continue
		}
		if action == "volume" {
			s.scene.Volume, s.view.Volume = value, value
		}
		dpi := max(96, s.widget.DPI())
		for _, e := range s.scene.Items {
			dirty := action == "volume" && e.Kind == "slider" && e.Text == "volume" ||
				action == "seek" && (e.Kind == "seekbar" || e.Kind == "time" && e.Text == "elapsed")
			if !dirty {
				continue
			}
			b := e.Box
			r := win.RECT{Left: int32((b.X - 6) * dpi / 96), Top: int32((b.Y - 4) * dpi / 96), Right: int32((b.X + b.W + 6) * dpi / 96), Bottom: int32((b.Y + b.H + 4) * dpi / 96)}
			win.InvalidateRect(s.widget.Handle(), &r, false)
		}
	}
}
func (d *desktop) track(id string) (domain.Track, bool) {
	for _, list := range [][]domain.Track{d.m.Tracks, d.m.Results} {
		for _, t := range list {
			if t.ID == id {
				return t, true
			}
		}
	}
	if t, ok := d.m.Local.Get(id); ok {
		return t, true
	}
	for _, t := range d.m.Queue.Snapshot().Queue {
		if t.ID == id {
			return t, true
		}
	}
	return domain.Track{}, false
}
func (d *desktop) surfaceAction(s *surface, a string) {
	if s.mini && (a == "full" || a == "settings" || a == "queue") {
		s.window.Hide()
		d.action(a)
		d.main.window.Show()
		_ = d.main.window.Activate()
		return
	}
	d.action(a)
}

func (d *desktop) action(a string) {
	m := d.m
	if d.sounds != nil && m.Settings.SnapshotPreferences().UISounds {
		d.sounds.action(a)
	}
	if strings.HasPrefix(a, "lyric-seek:") && m.Page == "lyrics" {
		index, err := strconv.Atoi(strings.TrimPrefix(a, "lyric-seek:"))
		if err != nil || index < 0 || index >= len(m.LyricLines) || m.LyricLines[index].At < 0 {
			return
		}
		position := m.LyricLines[index].At
		d.lyricHold, d.lastLyricIndex = time.Time{}, -1
		if current, ok := m.Current(); ok && current.ID == m.LyricTrack.ID && m.Duration > 0 && m.Audio != nil {
			m.Seek(position / m.Duration)
		} else {
			m.LyricFollow = true
			m.PlayAt(m.LyricTrack, m.Tracks, position)
		}
		return
	}
	if a == "back" && m.Page == "lyrics" {
		d.closeLyricsDrawer()
		return
	}
	if strings.HasPrefix(a, "choice:") {
		key := strings.TrimPrefix(a, "choice:")
		switch m.Page {
		case "themes":
			if model.Contains([]string{"dark-ink", "dark-lime", "dark-ocean", "dark-violet", "dark-amber"}, key) {
				d.changeSetting(func(s *preferences.Settings) { s.Theme = key }, func() {
					if m.Page == "themes" {
						m.GoPage("back")
					}
				})
			}
		case "languages":
			if key == "en" || key == "ru" {
				d.changeSetting(func(s *preferences.Settings) { s.Language = key }, func() {
					if m.Page == "languages" {
						m.GoPage("back")
					}
				})
			}
		}
		return
	}
	if strings.HasPrefix(a, "quick:") {
		key := strings.TrimPrefix(a, "quick:")
		if !model.Contains([]string{"like", "queue", "open-app", "settings", "shuffle", "previous", "next"}, key) {
			return
		}
		d.changeSetting(func(s *preferences.Settings) {
			if model.Contains(s.QuickActions, key) {
				var next []string
				for _, item := range s.QuickActions {
					if item != key {
						next = append(next, item)
					}
				}
				s.QuickActions = next
			} else if len(s.QuickActions) < 6 {
				s.QuickActions = append(s.QuickActions, key)
			}
		})
		return
	}
	if strings.HasPrefix(a, "output-select:") {
		id := strings.TrimPrefix(a, "output-select:")
		if m.Audio == nil || d.outputSwitch == nil {
			return
		}
		if id != "" {
			found := false
			for _, out := range d.outputs {
				if out.ID == id {
					found = true
					break
				}
			}
			if !found {
				return
			}
		}
		d.outputDesired = id
		m.Notice = ""
		if err := os.WriteFile(filepath.Join(m.Root, "output-device.txt"), []byte(id), 0600); err != nil {
			m.Fail(err)
		}
		d.outputSwitch.Request(id)
		d.refresh()
		return
	}
	if strings.HasPrefix(a, "page:") {
		m.GoPage(strings.TrimPrefix(a, "page:"))
		return
	}
	for _, prefix := range []string{"play:", "like:", "dislike:", "artist:", "lyrics-for:", "why:"} {
		if !strings.HasPrefix(a, prefix) {
			continue
		}
		id := strings.TrimPrefix(a, prefix)
		if prefix == "artist:" {
			m.OpenArtist(id)
			return
		}
		t, ok := d.track(id)
		if !ok {
			return
		}
		switch prefix {
		case "play:":
			if t.Path == "" && t.StreamURL == "" {
				openURL(t.PageURL)
				return
			}
			list := make([]domain.Track, 0, len(m.Tracks))
			for _, x := range m.Tracks {
				if x.Path != "" || x.StreamURL != "" {
					list = append(list, x)
				}
			}
			m.Wave = false
			m.Play(t, list)
		case "like:":
			m.Like(t)
		case "dislike:":
			m.Dislike(t)
		case "lyrics-for:":
			m.OpenLyricsFor(t)
		case "why:":
			m.ExplainTrack(t)
		}
		return
	}
	switch a {
	case "open-genius-lyrics":
		track := m.LyricTrack
		if track.ID == "" {
			track = m.ActiveTrack
		}
		openURL(lyrics.GeniusSearchURL(lyrics.Query{Title: track.Title, Artist: track.Artist}))
		return
	case "play-artist":
		m.PlayArtistTracks()
	case "focus-search":
		if d.edit != nil {
			_ = d.edit.SetFocus()
		}
		return
	case "back":
		m.GoPage("back")
	case "check-updates":
		d.checkUpdates()
		d.refresh()
	case "open-release":
		if d.updateRelease != nil {
			openURL(d.updateRelease.URL)
		}
	case "install-update":
		d.installUpdate()
	case "full":
		m.GoPage("full")
	case "lyrics":
		m.OpenLyrics()
	case "toggle-lyrics":
		if m.Page == "lyrics" {
			d.closeLyricsDrawer()
		} else if _, ok := m.Current(); ok {
			m.OpenLyrics()
		}
	case "edit-lyrics":
		lang := m.Settings.SnapshotPreferences().Language
		track := m.LyricTrack
		values, ok := d.prompt(lang, localize.Translate("editQuery", lang), localize.Translate("findLyrics", lang), []string{localize.Translate("titleField", lang), localize.Translate("artistField", lang)}, []string{domain.TrackSearchTitle(track.Title), track.Artist})
		if ok && strings.TrimSpace(values[0]) != "" {
			track.Title, track.Artist = strings.TrimSpace(values[0]), strings.TrimSpace(values[1])
			m.OpenLyricsFor(track)
		}
	case "like-current":
		if t, ok := m.Current(); ok {
			m.Like(t)
		}
	case "dislike-current":
		if t, ok := m.Current(); ok {
			m.Dislike(t)
		}
	case "artist-like":
		m.RateArtist(m.Artist, 1)
	case "artist-dislike":
		m.RateArtist(m.Artist, -1)
	case "artist-link":
		if m.ArtistInfo != nil {
			openURL(m.ArtistInfo.PageURL)
		}
	case "artist-current":
		if t, ok := m.Current(); ok {
			m.OpenArtist(t.Artist)
		}
	case "settings", "profile", "queue", "quick-actions":
		m.GoPage(a)
	case "outputs":
		m.GoPage("outputs")
		d.refreshOutputs()
	case "output-refresh":
		if m.Audio == nil {
			d.initAudio()
		} else {
			d.outputRetry = time.Time{}
			d.refreshOutputs()
		}
	case "mini":
		d.toggleMini()
	case "close-mini":
		if d.mini != nil {
			d.mini.window.Hide()
		}
	case "toggle":
		m.Toggle()
	case "next":
		m.Step(false)
	case "previous":
		m.Step(true)
	case "shuffle", "repeat":
		s := m.Queue.Status()
		if a == "shuffle" {
			s.Shuffle = !s.Shuffle
		} else {
			s.Repeat = !s.Repeat
		}
		m.Queue.SetOptions(s.Repeat, s.Shuffle)
		m.RefreshPrefetch()
		m.Save()
		d.refresh()
	case "play-wave":
		d.playWave()
	case "play-unknown":
		m.PlayUnknown()
	case "folder":
		dlg := walk.FileDialog{Title: localize.Translate("folder", m.Settings.SnapshotPreferences().Language)}
		ok, err := dlg.ShowBrowseFolder(d.main.window)
		if err != nil {
			m.Fail(err)
		} else if ok {
			m.AddFolder(dlg.FilePath)
		}
	case "theme":
		m.GoPage("themes")
	case "language":
		m.GoPage("languages")
	case "toggle-recommend":
		d.changeSetting(func(s *preferences.Settings) { s.KeepRecommendations = !s.KeepRecommendations })
	case "toggle-autoplay":
		d.changeSetting(func(s *preferences.Settings) { s.Autoplay = !s.Autoplay })
	case "cycle-animations":
		d.changeSetting(func(s *preferences.Settings) { s.Animations = ui.NextAnimationMode(s.Animations) })
	case "toggle-ui-sounds":
		d.changeSetting(func(s *preferences.Settings) { s.UISounds = !s.UISounds }, func() {
			if d.m.Settings.SnapshotPreferences().UISounds && d.sounds != nil {
				d.sounds.play("confirm")
			}
		})
	case "toggle-tray":
		d.changeSetting(func(s *preferences.Settings) { s.HideToTrayOnClose = !s.HideToTrayOnClose })
	case "mute":
		volume := m.Queue.Status().Volume
		if volume > 0 {
			d.lastVolume = volume
			m.SetVolume(0)
		} else {
			m.SetVolume(max(0.01, map[bool]float64{true: d.lastVolume, false: 0.75}[d.lastVolume > 0]))
		}
		m.SaveVolume()
		d.refresh()
	case "intro-next":
		if d.intro < 3 {
			d.intro++
			d.refresh()
		} else {
			d.finishIntro()
		}
	case "intro-skip":
		d.finishIntro()
	case "profile-edit":
		d.editProfile()
	case "export":
		d.exportProfile()
	case "import":
		d.importProfile()
	case "import-qr":
		d.importProfileImage()
	case "save-qr":
		d.saveProfileQR()
	case "copy-qr":
		if err := walk.Clipboard().SetText(d.qrFull); err != nil {
			m.Fail(err)
		} else {
			m.Notice = localize.Translate("qrCopied", m.Settings.SnapshotPreferences().Language)
			d.refresh()
		}
	case "qr-next":
		d.showQRFrame(d.qrIndex+1, false)
	case "qr-prev":
		d.showQRFrame(d.qrIndex-1, false)
	case "qr-legacy":
		d.showQRFrame(0, !d.qrLegacy)
	}
}
func (d *desktop) changeSetting(f func(*preferences.Settings), after ...func()) {
	d.m.WriteSetting(f, func(err error) {
		if err != nil {
			d.m.Fail(err)
			d.refresh()
			return
		}
		d.m.Notice = ""
		if len(after) > 0 {
			after[0]()
		}
		d.refresh()
	})
}
func (d *desktop) finishIntro() {
	_ = os.WriteFile(filepath.Join(d.m.Root, "intro-complete"), []byte("1"), 0600)
	d.m.History = nil
	d.m.GoPage("home")
	d.showNewChangelog()
}
func (d *desktop) playWave() {
	m := d.m
	m.WaveArtists = nil
	m.Wave = true
	m.GoPage("wave")
	for _, t := range m.Tracks {
		if t.Path != "" || t.StreamURL != "" {
			m.Play(t, m.Tracks)
			return
		}
	}
	m.Notice = localize.Translate("addMusicFirst", m.Settings.SnapshotPreferences().Language)
	d.refresh()
}

func (d *desktop) editProfile() {
	cfg := d.m.Settings.SnapshotPreferences()
	lang := cfg.Language
	v, ok := d.prompt(lang, localize.Translate("profile", lang), localize.Translate("save", lang), []string{localize.Translate("name", lang)}, []string{cfg.ProfileName})
	if !ok {
		return
	}
	name := profile.LimitName(v[0])
	d.changeSetting(func(s *preferences.Settings) { s.ProfileName = name })
}
func (d *desktop) exportProfile() {
	if d.m.Settings.SnapshotPreferences().ProfileName == "" {
		d.m.Notice = localize.Translate("noProfile", d.m.Settings.SnapshotPreferences().Language)
		d.refresh()
		return
	}
	d.m.ExportProfile(func(q profile.EncryptedQR, err error) {
		if err != nil {
			if errors.Is(err, profile.ErrQRTooLarge) {
				d.m.Notice = localize.Translate("qrTooLarge", d.m.Settings.SnapshotPreferences().Language)
				d.refresh()
				return
			}
			d.m.Fail(err)
			return
		}
		frames, err := profileqr.Split(q.Payload)
		if err != nil || len(frames) == 0 {
			d.m.Notice = localize.Translate("qrTooLarge", d.m.Settings.SnapshotPreferences().Language)
			d.refresh()
			return
		}
		if err := d.r.PrepareProfileQR(frames[0]); err != nil {
			log.Printf("render profile QR: %v", err)
			d.m.Notice = localize.Translate("qrRenderFailed", d.m.Settings.SnapshotPreferences().Language)
			d.refresh()
			return
		}
		d.qrFull, d.qrFrames, d.qrIndex, d.qrLegacy = q.Payload, frames, 0, false
		d.qrPayload = frames[0]
		d.qrCode = q.Code
		d.m.GoPage("qr")
	})
}

func (d *desktop) showQRFrame(index int, legacy bool) {
	if index < 0 || index >= len(d.qrFrames) || legacy && len(d.qrFull) > 2331 {
		return
	}
	payload := d.qrFrames[index]
	if legacy {
		payload = d.qrFull
	}
	if err := d.r.PrepareProfileQR(payload); err != nil {
		d.m.Fail(err)
		return
	}
	d.qrIndex, d.qrLegacy, d.qrPayload = index, legacy, payload
	d.refresh()
}
func (d *desktop) importProfile() {
	lang := d.m.Settings.SnapshotPreferences().Language
	payload, _ := walk.Clipboard().Text()
	v, ok := d.prompt(lang, localize.Translate("import", lang), localize.Translate("save", lang), []string{localize.Translate("payload", lang), localize.Translate("code", lang)}, []string{payload, ""})
	if !ok {
		return
	}
	d.applyProfileImport(v[0], v[1], lang)
}

func (d *desktop) applyProfileImport(payload, code, lang string) {
	d.m.ImportProfile(payload, code, func(err error) {
		if err != nil {
			log.Printf("profile import: %v", err)
			d.m.Notice = localize.Translate("invalidTransfer", lang)
			d.refresh()
		} else {
			d.m.GoPage("profile")
		}
	})
}

var shellExecute = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

func openURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return
	}
	op, _ := syscall.UTF16PtrFromString("open")
	p, _ := syscall.UTF16PtrFromString(raw)
	shellExecute.Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
}
