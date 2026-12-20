//go:build windows

package app

import (
	"errors"
	"log"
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

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
	"github.com/nanodevmc/caolis/internal/releaseinfo"
	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
	"github.com/nanodevmc/caolis/windows/internal/app/instance"
	"github.com/nanodevmc/caolis/windows/internal/app/lifecycle"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/miniwindow"
	"github.com/nanodevmc/caolis/windows/internal/app/outputswitch"
	"github.com/nanodevmc/caolis/windows/internal/app/storage"
	"github.com/nanodevmc/caolis/windows/internal/app/updater"
	"github.com/nanodevmc/caolis/windows/internal/app/windowframe"
)

type surface struct {
	window               *walk.MainWindow
	widget               *walk.CustomWidget
	mini                 bool
	scene                scene
	view                 view
	palette              palette
	pressed, drag, hover string
	active               rect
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
	m                           *model
	main, mini                  *surface
	edit                        *walk.LineEdit
	tray                        *walk.NotifyIcon
	trayActions                 []*walk.Action
	trayLanguage                string
	r                           *renderer
	icon                        *walk.Icon
	intro                       int
	qrPayload, qrCode           string
	updateRelease               *releaseinfo.Release
	updateBusy                  bool
	updateStatus                string
	phase                       float64
	lastFrame, lastSave         time.Time
	stop                        chan struct{}
	shutdownDone                chan struct{}
	exitGuard                   *lifecycle.ExitWatchdog
	exiting, settingEdit        bool
	editRect                    rect
	editLanguage, editTheme     string
	captionTheme                string
	captionSet                  bool
	caption                     *walk.CustomWidget
	editBrush                   win.HBRUSH
	outputs                     []outputDevice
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
	lyricLayout                 lyricLayoutCache
	lastVolume                  float64
	playbackActive              atomic.Bool
	frames                      frameGate
	searchQueued                bool
	transition                  *playerTransition
	drawer                      *lyricsDrawerTransition
}

type playerTransition struct {
	started          time.Time
	base, foreground scene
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
	mode := d.m.settings.SnapshotPreferences().Animations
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
		if f, err := os.OpenFile(filepath.Join(dir, "caolis.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
			defer f.Close()
			log.SetOutput(f)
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
	d.m, err = newModel(root, post, func() { d.refresh() })
	if err != nil {
		return err
	}
	log.Print("model created")
	d.r, err = newRenderer(post, func() { d.invalidate() }, d.findArt)
	if err != nil {
		return err
	}
	defer d.r.close()
	go storage.RunTemporaryCleanup(d.stop, root, filepath.Dir(d.r.fontPath))
	log.Print("renderer created")
	d.r.lookup = d.m.remote.LookupArtwork
	iconPath := filepath.Join(filepath.Dir(d.r.fontPath), "caolis.ico")
	b, _ := assets.ReadFile("assets/caolis.ico")
	_ = os.WriteFile(iconPath, b, 0600)
	d.icon, _ = walk.NewIconFromFile(iconPath)
	if d.icon != nil {
		_ = mw.SetIcon(d.icon)
		defer d.icon.Dispose()
	}
	theme := d.m.settings.SnapshotPreferences().Theme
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
	d.edit.SetFont(d.r.font(15, false, false))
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
			d.m.goPage("home")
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
		d.m.page = "intro"
	} else {
		d.showNewChangelog()
	}
	d.refresh()
	d.m.scan()
	if len(os.Args) == 3 && os.Args[1] == "--play-artist" && strings.TrimSpace(os.Args[2]) != "" {
		d.m.autoPlayArtist = strings.TrimSpace(os.Args[2])
		d.m.openArtist(d.m.autoPlayArtist)
	}
	log.Print("entering message loop")
	d.initAudio()
	d.checkUpdates()
	go d.animate()
	mw.Show()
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
	if !d.exiting && d.tray != nil && d.tray.Visible() {
		*cancel = true
		d.main.window.Hide()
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
		pos, dur := d.m.position, d.m.duration
		if d.seekDragging {
			pos = d.pendingSeek * dur
		}
		if tr := d.drawer; !s.mini && tr != nil && s.view.page == "lyrics" {
			offset := drawerOffset(tr.from, tr.to, time.Since(tr.started))
			base, panel := drawerPaintScenes(s.scene, offset, v)
			d.r.paint(c, base, update, "", s.palette, d.m.levels, v.playing && !v.loading, d.phase, d.qrPayload, pos, dur)
			d.r.paint(c, panel, update, "", s.palette, d.m.levels, v.playing && !v.loading, d.phase, d.qrPayload, pos, dur)
		} else if tr := d.transition; !s.mini && tr != nil {
			expansion := playerExpansion(time.Since(tr.started), tr.opening)
			under, foreground, ok := playerMorphScenes(tr.base, tr.foreground, expansion)
			if !ok {
				under = tr.base
				foreground = slideScene(tr.foreground, slideOffset(s.scene.height, time.Since(tr.started), tr.opening))
			}
			d.r.paint(c, under, update, "", s.palette, d.m.levels, v.playing && !v.loading, d.phase, d.qrPayload, pos, dur)
			d.r.paint(c, foreground, update, "", s.palette, d.m.levels, v.playing && !v.loading, d.phase, d.qrPayload, pos, dur)
		} else {
			d.r.paint(c, s.scene, update, s.hover, s.palette, d.m.levels, v.playing && !v.loading, d.phase, d.qrPayload, pos, dur)
		}
		if s.focus > 0 {
			var focus int
			for i, e := range s.scene.items {
				if s.scene.focusable(i) {
					focus++
					if focus == s.focus {
						p := s.palette
						d.r.fill(c, rect{e.box.X, e.box.Y, e.box.W, 2}, p["accent"], 0)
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
			if d.m != nil && d.m.page == "lyrics" {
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
		action, box := s.scene.hit(x, y)
		if s.mini && action == "" {
			d.beginMiniDrag(s, physicalX, physicalY)
			return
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
			action, _ := s.scene.hit(x, y)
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
				d.m.seek(d.pendingSeek)
				d.invalidateSliders("seek", 0)
			} else if s.drag == "volume" {
				d.m.saveVolume()
			}
			s.drag = ""
			win.ReleaseCapture()
			return
		}
		action, _ := s.scene.hit(x, y)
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
		if d.m.page == "lyrics" {
			if d.drawer != nil {
				return
			}
			if !s.scene.drawerBounds.has(x, y) {
				step := wheelScrollStep(delta, s.scene.basePixelScroll)
				if s.scene.basePixelScroll && !s.scene.baseScrollArea.has(x, y) {
					return
				}
				page := d.m.previousPage
				offset := d.m.pageScroll[page]
				if delta > 0 {
					offset -= step
				} else {
					offset += step
				}
				d.m.pageScroll[page] = min(max(0, offset), s.scene.baseMaxScroll)
				d.refresh()
				return
			}
			if !s.scene.scrollArea.has(x, y) {
				return
			}
			d.lyricHold = time.Now().Add(8 * time.Second)
			d.lastLyricIndex = -1
		}
		step := wheelScrollStep(delta, s.scene.pixelScroll)
		if s.scene.pixelScroll {
			if !s.scene.scrollArea.has(x, y) {
				return
			}
		}
		if delta > 0 {
			d.m.scroll = max(0, d.m.scroll-step)
		} else {
			d.m.scroll = min(s.scene.maxScroll, d.m.scroll+step)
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
			d.m.toggle()
		case walk.KeyLeft:
			if d.m.duration > 0 {
				d.m.seek((d.m.position - 5) / d.m.duration)
			}
		case walk.KeyRight:
			if d.m.duration > 0 {
				d.m.seek((d.m.position + 5) / d.m.duration)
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
			for i := range s.scene.items {
				if s.scene.focusable(i) {
					n++
				}
			}
			if n > 0 {
				s.focus = s.focus%n + 1
				_ = w.Invalidate()
			}
		case walk.KeyReturn:
			n := 0
			for i, e := range s.scene.items {
				if s.scene.focusable(i) {
					n++
					if n == s.focus {
						d.surfaceAction(s, e.action)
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
func (d *desktop) view(mini bool) view {
	m := d.m
	if m == nil {
		return view{}
	}
	cfg := m.settings.SnapshotPreferences()
	state := m.queue.Status()
	current, ok := m.current()
	if ok {
		current.Liked = contains(cfg.LikedTrackIDs, current.ID)
	}
	page := m.page
	if mini {
		page = "mini"
	}
	v := view{page: page, lang: cfg.Language, theme: cfg.Theme, query: m.query, notice: m.notice, artist: m.artist, profile: cfg.ProfileName, tracks: m.tracks, current: current, hasCurrent: ok, playing: state.IsPlaying, loading: m.loading, searching: m.searching || m.searchIndexPending || m.searchRankPending, scanning: m.scanning, ranking: m.rankPending, wave: m.wave, position: m.position, duration: m.duration, volume: state.Volume, levels: m.levels, scroll: m.scroll, lyricLoading: m.lyricLoading, intro: d.intro, qr: d.qrCode, outputs: d.outputs}
	if page == "lyrics" {
		v.lyricLines = m.lyricLines
		v.overlayPage = m.previousPage
		v.overlayScroll = m.pageScroll[m.previousPage]
		v.lyricTitle, v.lyricArtist = domain.TrackSearchTitle(m.lyricTrack.Title), m.lyricTrack.Artist
		if m.lyric != nil {
			v.lyricSource = m.lyric.Source
		}
		v.lyricFollows = ok && current.ID == m.lyricTrack.ID
	}
	if d.seekDragging {
		v.position = d.pendingSeek * m.duration
	}
	if d.outputSwitch != nil {
		v.selectedOutput = d.outputSwitch.Selected()
	}
	if page == "outputs" && d.audioEnabled {
		if d.audioInit || d.outputSwitch != nil && d.outputSwitch.Busy() {
			v.outputStatus = localize.Translate("loading", cfg.Language)
		} else if m.audio == nil || d.outputSwitch != nil && !d.outputSwitch.Ready() {
			v.outputStatus = localize.Translate("audioUnavailable", cfg.Language)
		}
	}
	v.tray = cfg.HideToTrayOnClose
	v.animations = cfg.Animations
	if page == "profile" {
		signals := m.profileSignals(cfg)
		v.profileLanguages = languageStats(signals.LanguagePlays, cfg.Language)
		v.profileArtists = profileStats(signals.ArtistPlays)
		v.profileGenres = profileStats(signals.GenrePlays)
		for _, count := range signals.TrackPlays {
			if count > 0 {
				v.profilePlays += count
				v.profileTracks++
			}
		}
	}
	switch page {
	case "changelog":
		v.infoLines = append([]string{caolis.Version()}, updater.Lines(releaseinfo.Notes(caolis.Changelog, caolis.Version(), cfg.Language))...)
	case "updates":
		v.appVersion, v.updateStatus, v.updateBusy = caolis.Version(), d.updateStatus, d.updateBusy
		v.updateAvailable = d.updateRelease != nil
		v.updateInstallable = d.updateRelease != nil && d.updateRelease.WindowsInstaller != nil
		if d.updateRelease != nil {
			if !d.updateBusy && d.updateStatus == "" {
				v.updateStatus = localize.Translate("updateAvailable", cfg.Language) + " " + d.updateRelease.Version
			}
			v.infoLines = updater.Lines(d.updateRelease.Notes)
		}
	case "statistics":
		v.infoLines = statisticsLines(m.stats.MonthlySummaries(), cfg.Language)
	case "why":
		v.infoLines = m.explanation
	}
	if page == "artist" && m.artistLoading {
		v.artistLoading = true
	}
	v.quickActions = cfg.QuickActions
	v.recommend = cfg.KeepRecommendations
	v.autoplay = cfg.Autoplay
	v.shuffle = state.Shuffle
	v.repeat = state.Repeat
	if page == "artist" && m.artistInfo == nil {
		if m.artistInfoLoading {
			v.artistSummary = localize.Translate("loading", cfg.Language)
		} else {
			v.artistSummary = localize.Translate("noArtistInfo", cfg.Language)
		}
	}
	if m.artistInfo != nil {
		v.artistSummary = m.artistInfo.Summary
		v.artistURL = m.artistInfo.PageURL
	}
	return v
}
func (d *desktop) refreshSurface(s *surface) {
	if s == nil || s.widget == nil || d.m == nil {
		return
	}
	b := s.widget.ClientBounds()
	oldPage, oldScene := s.view.page, s.scene
	s.view = d.view(s.mini)
	if !s.mini {
		if s.view.page == "lyrics" && len(s.view.lyricLines) > 0 && b.Width >= 100 {
			width := lyricsDrawerBounds(b.Width, b.Height).W - 40
			d.lyricLayout.prepare(d.m.lyricID, width, s.view.lyricLines)
			s.view.wrappedLyrics, s.view.lyricStarts = d.lyricLayout.rows, d.lyricLayout.starts
			s.view.lyricsWrapped = true
		} else if s.view.page != "lyrics" {
			d.lyricLayout = lyricLayoutCache{}
		}
	}
	s.palette = colorscheme.Colors(s.view.theme)
	s.scene = buildScene(s.view, b.Width, b.Height)
	if !s.mini && oldPage != "" && oldPage != s.view.page && oldScene.width == s.scene.width && oldScene.height == s.scene.height {
		if s.view.page == "lyrics" && d.animationsEnabled() {
			d.transition = nil
			tr := &lyricsDrawerTransition{started: time.Now(), from: s.scene.drawerBounds.W, to: 0}
			d.drawer = tr
			d.animateLyricsDrawer(tr)
		} else if oldPage != "lyrics" && s.view.page != "lyrics" && (oldPage == "full" || s.view.page == "full") && d.animationsEnabled() {
			d.drawer = nil
			tr := &playerTransition{started: time.Now(), opening: s.view.page == "full"}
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
		d.m.scroll = min(max(0, d.m.scroll), s.scene.maxScroll)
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
			if time.Since(tr.started) >= drawerTransitionDuration {
				d.drawer = nil
				if tr.closing && d.m.page == "lyrics" {
					d.m.goPage("back")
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
	if d.m.page != "lyrics" || d.drawer != nil && d.drawer.closing {
		return
	}
	if !d.animationsEnabled() || d.main == nil || d.main.scene.drawerBounds.W <= 0 {
		d.drawer = nil
		d.m.goPage("back")
		return
	}
	from := 0
	if tr := d.drawer; tr != nil {
		from = drawerOffset(tr.from, tr.to, time.Since(tr.started))
	}
	tr := &lyricsDrawerTransition{started: time.Now(), from: from, to: d.main.scene.drawerBounds.W, closing: true}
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
			if time.Since(tr.started) >= playerTransitionDuration {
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
	theme := d.m.settings.SnapshotPreferences().Theme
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
	d.playbackActive.Store(d.main.view.playing && !d.main.view.loading)
	if d.edit != nil {
		b := d.main.scene.search
		visible := b.W > 0 && b.H > 0 && d.transition == nil && d.drawer == nil
		if visible {
			cfg := d.m.settings.SnapshotPreferences()
			if b != d.editRect {
				_ = d.edit.SetBounds(wr(b))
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

func (d *desktop) invalidatePlayback(before float64, levelsChanged bool) {
	for _, s := range []*surface{d.main, d.mini} {
		if s == nil || s.widget == nil {
			continue
		}
		dpi := max(96, s.widget.DPI())
		for _, e := range s.scene.items {
			// Windows combines invalid rectangles into one bounding rectangle.
			// Only repaint regions whose displayed value actually changed.
			dirty := e.kind == "wave" && levelsChanged
			if e.kind == "seekbar" && d.m.duration > 0 {
				dirty = seekPixel(before, d.m.duration, e.box.W) != seekPixel(d.m.position, d.m.duration, e.box.W)
			}
			if e.kind == "time" && e.text == "elapsed" {
				dirty = int(before) != int(d.m.position)
			}
			if e.kind == "lyric-line" {
				dirty = lyricVisualStep(e, before) != lyricVisualStep(e, d.m.position)
			}
			if !dirty {
				continue
			}
			b := e.box
			r := win.RECT{Left: int32(b.X * dpi / 96), Top: int32(b.Y * dpi / 96), Right: int32((b.X + b.W) * dpi / 96), Bottom: int32((b.Y + b.H) * dpi / 96)}
			win.InvalidateRect(s.widget.Handle(), &r, false)
		}
	}
}

func (d *desktop) followLyrics(now time.Time) bool {
	m := d.m
	if m.page != "lyrics" || len(m.lyricLines) == 0 {
		return false
	}
	current, ok := m.current()
	if !ok || current.ID != m.lyricTrack.ID || m.lyricLines[0].at < 0 {
		return false
	}
	if d.lastLyricID != m.lyricID {
		d.lastLyricID, d.lastLyricIndex = m.lyricID, -1
		d.lyricHold = time.Time{}
	}
	if now.Before(d.lyricHold) {
		return false
	}
	index := sort.Search(len(m.lyricLines), func(i int) bool { return m.lyricLines[i].at > m.position }) - 1
	if index < 0 || index == d.lastLyricIndex {
		return false
	}
	if index >= len(d.main.scene.lyricRows) {
		return false
	}
	d.lastLyricIndex = index
	row := d.main.scene.lyricRows[index]
	b := d.main.scene.scrollArea
	visible := max(1, b.H/34)
	next := min(d.main.scene.maxScroll, max(0, row-visible/2))
	if next == m.scroll {
		return true
	}
	m.scroll = next
	return true
}

// Opening a driver can block. Retry after a device is connected without
// blocking the interface. The isolated visual QA surface never enables audio.
func (d *desktop) initAudio() {
	if !d.audioEnabled || d.audioInit || d.m.audio != nil || d.exiting {
		return
	}
	first := d.lastAudioInit.IsZero()
	d.audioInit, d.lastAudioInit = true, time.Now()
	go func() {
		audio, err := newAudioOutput()
		select {
		case <-d.stop:
			if audio != nil {
				audio.close()
			}
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				if audio != nil {
					go audio.close()
				}
				return
			}
			d.audioInit = false
			if err != nil {
				log.Printf("audio output: %v", err)
				if first || d.m.page == "outputs" {
					d.m.notice = localize.Translate("audioUnavailable", d.m.settings.SnapshotPreferences().Language)
				}
			} else {
				d.m.audio = audio
				d.outputSwitch = outputswitch.New(audio.selectDevice, d.main.window.Synchronize, func(err error) {
					if err != nil {
						d.outputRetry = time.Now().Add(30 * time.Second)
						if d.m.page == "outputs" {
							d.m.fail(err)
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
	if d.m.audio == nil || d.outputBusy || d.exiting {
		return
	}
	d.outputBusy = true
	d.lastOutputCheck = time.Now()
	audio := d.m.audio
	go func() {
		devices, err := audio.devices()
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
				if d.m.page == "outputs" {
					d.m.fail(err)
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
				target := availableOutput(d.outputDesired, devices)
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

func availableOutput(desired string, devices []outputDevice) string {
	for _, d := range devices {
		if d.ID == desired {
			return desired
		}
	}
	return ""
}

func (d *desktop) animate() {
	t := time.NewTicker(33 * time.Millisecond)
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
				if !d.exiting && d.audioEnabled && d.m.audio == nil && time.Since(d.lastAudioInit) >= 30*time.Second {
					d.initAudio()
				}
				if !d.exiting && (d.audioEnabled || d.m.page == "outputs") {
					d.refreshOutputs()
				}
			})
		case <-t.C:
			if !d.playbackActive.Load() {
				continue
			}
			d.frames.post(d.main.window.Synchronize, func() {
				if d.exiting || !d.playbackActive.Load() {
					return
				}
				now := time.Now()
				before := d.m.position
				beforeLevels := d.m.levels
				d.m.tick()
				playing := d.main.view.playing
				if d.followLyrics(now) {
					d.refresh()
				}
				if playing {
					d.phase = float64(now.UnixMilli()%100000) / 350
					d.invalidatePlayback(before, beforeLevels != d.m.levels)
				}
				if now.Sub(d.lastSave) > 5*time.Second && before != d.m.position {
					if t, ok := d.m.current(); ok {
						d.m.savePosition(t.ID, d.m.position)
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
	d.m.closing = true
	d.m.refreshPrefetch()
	d.playbackActive.Store(false)
	if d.m.audio != nil {
		d.m.audio.silence()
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
	if d.m.loadCancel != nil {
		d.m.loadCancel()
	}
	if d.m.searchCancel != nil {
		d.m.searchCancel()
	}
	if d.m.lyricCancel != nil {
		d.m.lyricCancel()
	}
	if d.m.artistCancel != nil {
		d.m.artistCancel()
	}
	if d.m.discoveryCancel != nil {
		d.m.discoveryCancel()
	}
	if d.m.scanCancel != nil {
		d.m.scanCancel()
	}
	d.m.save()
	m, done := d.m, d.shutdownDone
	go func() {
		defer close(done)
		if m.sessionWriter != nil {
			m.sessionWriter.Close()
		}
		if m.statsWriter != nil {
			m.statsWriter.Close()
		}
		if m.settingsWriter != nil {
			m.settingsWriter.Close()
		}
		if m.audio != nil {
			m.audio.close()
		}
		log.Print("shutdown resources released")
	}()
	return done
}

// Called after the message loop has ended, while the exit watchdog is active.
func (d *desktop) shutdown() {
	<-d.startShutdown()
}

func (d *desktop) findArt(id string) (artData, bool) {
	var t domain.Track
	var ok bool
	if id == "artist:"+d.m.artist && d.m.artistInfo != nil {
		return artData{url: d.m.artistInfo.ArtworkURL}, true
	}
	if t, ok = d.m.local.Get(id); !ok {
		for _, list := range [][]domain.Track{d.m.tracks, d.m.results} {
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
		if x, yes := d.m.current(); yes && x.ID == id {
			t, ok = x, true
		}
	}
	if !ok {
		return artData{}, false
	}
	art := artData{data: t.Artwork, path: t.ArtworkPath, url: t.ArtworkURL, title: t.Title, artist: t.Artist, album: t.Album}
	if t.ArtworkType != "" && t.Path != "" {
		art.embedded = t.Path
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
	for _, run := range []func(){func() { d.main.window.Show(); _ = d.main.window.Activate() }, d.toggleMini, d.m.toggle, func() { d.m.step(false) }, d.quit} {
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
	lang := d.m.settings.SnapshotPreferences().Language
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
			d.m.fail(err)
			return
		}
		_ = w.SetTitle("Caolis · " + localize.Translate("mini", d.m.settings.SnapshotPreferences().Language))
		win.SetMenu(w.Handle(), 0)
		w.StatusBar().SetVisible(false)
		w.SetToolBar(nil)
		miniwindow.Configure(w)
		if err = setFillLayout(w); err != nil {
			w.Dispose()
			d.m.fail(err)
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
			d.m.fail(err)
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
func (d *desktop) slide(action string, r rect, x int) {
	f := max(0, min(1, float64(x-r.X)/float64(max(1, r.W))))
	if action == "seek" {
		d.seekDragging = true
		d.pendingSeek = f
		d.invalidateSliders("seek", f)
	} else if action == "volume" {
		d.m.setVolume(f)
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
			s.scene.volume, s.view.volume = value, value
		}
		dpi := max(96, s.widget.DPI())
		for _, e := range s.scene.items {
			dirty := action == "volume" && e.kind == "slider" && e.text == "volume" ||
				action == "seek" && (e.kind == "seekbar" || e.kind == "time" && e.text == "elapsed")
			if !dirty {
				continue
			}
			b := e.box
			r := win.RECT{Left: int32((b.X - 6) * dpi / 96), Top: int32((b.Y - 4) * dpi / 96), Right: int32((b.X + b.W + 6) * dpi / 96), Bottom: int32((b.Y + b.H + 4) * dpi / 96)}
			win.InvalidateRect(s.widget.Handle(), &r, false)
		}
	}
}
func (d *desktop) track(id string) (domain.Track, bool) {
	for _, list := range [][]domain.Track{d.m.tracks, d.m.results} {
		for _, t := range list {
			if t.ID == id {
				return t, true
			}
		}
	}
	if t, ok := d.m.local.Get(id); ok {
		return t, true
	}
	for _, t := range d.m.queue.Snapshot().Queue {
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
	if strings.HasPrefix(a, "lyric-seek:") && m.page == "lyrics" {
		index, err := strconv.Atoi(strings.TrimPrefix(a, "lyric-seek:"))
		if err != nil || index < 0 || index >= len(m.lyricLines) || m.lyricLines[index].at < 0 {
			return
		}
		position := m.lyricLines[index].at
		d.lyricHold, d.lastLyricIndex = time.Time{}, -1
		if current, ok := m.current(); ok && current.ID == m.lyricTrack.ID {
			if m.duration > 0 {
				m.seek(position / m.duration)
			}
		} else {
			m.lyricFollow = true
			m.playAt(m.lyricTrack, m.tracks, position)
		}
		return
	}
	if a == "back" && m.page == "lyrics" {
		d.closeLyricsDrawer()
		return
	}
	if strings.HasPrefix(a, "choice:") {
		key := strings.TrimPrefix(a, "choice:")
		switch m.page {
		case "themes":
			if contains([]string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"}, key) {
				d.changeSetting(func(s *preferences.Settings) { s.Theme = key }, func() {
					if m.page == "themes" {
						m.goPage("back")
					}
				})
			}
		case "languages":
			if key == "en" || key == "ru" {
				d.changeSetting(func(s *preferences.Settings) { s.Language = key }, func() {
					if m.page == "languages" {
						m.goPage("back")
					}
				})
			}
		}
		return
	}
	if strings.HasPrefix(a, "quick:") {
		key := strings.TrimPrefix(a, "quick:")
		if !contains([]string{"like", "queue", "open-app", "settings", "shuffle"}, key) {
			return
		}
		d.changeSetting(func(s *preferences.Settings) {
			if contains(s.QuickActions, key) {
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
		if m.audio == nil || d.outputSwitch == nil {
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
		m.notice = ""
		if err := os.WriteFile(filepath.Join(m.root, "output-device.txt"), []byte(id), 0600); err != nil {
			m.fail(err)
		}
		d.outputSwitch.Request(id)
		d.refresh()
		return
	}
	if strings.HasPrefix(a, "page:") {
		m.goPage(strings.TrimPrefix(a, "page:"))
		return
	}
	for _, prefix := range []string{"play:", "like:", "dislike:", "artist:", "lyrics-for:", "why:"} {
		if !strings.HasPrefix(a, prefix) {
			continue
		}
		id := strings.TrimPrefix(a, prefix)
		if prefix == "artist:" {
			m.openArtist(id)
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
			list := make([]domain.Track, 0, len(m.tracks))
			for _, x := range m.tracks {
				if x.Path != "" || x.StreamURL != "" {
					list = append(list, x)
				}
			}
			m.wave = false
			m.play(t, list)
		case "like:":
			m.like(t)
		case "dislike:":
			m.dislike(t)
		case "lyrics-for:":
			m.openLyricsFor(t)
		case "why:":
			m.explainTrack(t)
		}
		return
	}
	switch a {
	case "play-artist":
		m.playArtistTracks()
	case "focus-search":
		if d.edit != nil {
			_ = d.edit.SetFocus()
		}
		return
	case "back":
		m.goPage("back")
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
		m.goPage("full")
	case "lyrics":
		m.openLyrics()
	case "toggle-lyrics":
		if m.page == "lyrics" {
			d.closeLyricsDrawer()
		} else if _, ok := m.current(); ok {
			m.openLyrics()
		}
	case "edit-lyrics":
		lang := m.settings.SnapshotPreferences().Language
		track := m.lyricTrack
		values, ok := d.prompt(lang, localize.Translate("editQuery", lang), localize.Translate("findLyrics", lang), []string{localize.Translate("titleField", lang), localize.Translate("artistField", lang)}, []string{domain.TrackSearchTitle(track.Title), track.Artist})
		if ok && strings.TrimSpace(values[0]) != "" {
			track.Title, track.Artist = strings.TrimSpace(values[0]), strings.TrimSpace(values[1])
			m.openLyricsFor(track)
		}
	case "like-current":
		if t, ok := m.current(); ok {
			m.like(t)
		}
	case "dislike-current":
		if t, ok := m.current(); ok {
			m.dislike(t)
		}
	case "artist-link":
		if m.artistInfo != nil {
			openURL(m.artistInfo.PageURL)
		}
	case "artist-current":
		if t, ok := m.current(); ok {
			m.openArtist(t.Artist)
		}
	case "settings", "profile", "queue", "quick-actions":
		m.goPage(a)
	case "outputs":
		m.goPage("outputs")
		d.refreshOutputs()
	case "output-refresh":
		if m.audio == nil {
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
		m.toggle()
	case "next":
		m.step(false)
	case "previous":
		m.step(true)
	case "shuffle", "repeat":
		s := m.queue.Status()
		if a == "shuffle" {
			s.Shuffle = !s.Shuffle
		} else {
			s.Repeat = !s.Repeat
		}
		m.queue.SetOptions(s.Repeat, s.Shuffle)
		m.refreshPrefetch()
		m.save()
		d.refresh()
	case "play-wave":
		d.playWave()
	case "folder":
		dlg := walk.FileDialog{Title: localize.Translate("folder", m.settings.SnapshotPreferences().Language)}
		ok, err := dlg.ShowBrowseFolder(d.main.window)
		if err != nil {
			m.fail(err)
		} else if ok {
			m.addFolder(dlg.FilePath)
		}
	case "theme":
		m.goPage("themes")
	case "language":
		m.goPage("languages")
	case "toggle-recommend":
		d.changeSetting(func(s *preferences.Settings) { s.KeepRecommendations = !s.KeepRecommendations })
	case "toggle-autoplay":
		d.changeSetting(func(s *preferences.Settings) { s.Autoplay = !s.Autoplay })
	case "cycle-animations":
		d.changeSetting(func(s *preferences.Settings) { s.Animations = nextAnimationMode(s.Animations) })
	case "mute":
		volume := m.queue.Status().Volume
		if volume > 0 {
			d.lastVolume = volume
			m.setVolume(0)
		} else {
			m.setVolume(max(0.01, map[bool]float64{true: d.lastVolume, false: 0.75}[d.lastVolume > 0]))
		}
		m.saveVolume()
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
		if err := walk.Clipboard().SetText(d.qrPayload); err != nil {
			m.fail(err)
		} else {
			m.notice = localize.Translate("qrCopied", m.settings.SnapshotPreferences().Language)
			d.refresh()
		}
	}
}
func (d *desktop) changeSetting(f func(*preferences.Settings), after ...func()) {
	d.m.writeSetting(f, func(err error) {
		if err != nil {
			d.m.fail(err)
			d.refresh()
			return
		}
		d.m.notice = ""
		if len(after) > 0 {
			after[0]()
		}
		d.refresh()
	})
}
func (d *desktop) finishIntro() {
	_ = os.WriteFile(filepath.Join(d.m.root, "intro-complete"), []byte("1"), 0600)
	d.m.history = nil
	d.m.goPage("home")
	d.showNewChangelog()
}
func (d *desktop) playWave() {
	m := d.m
	m.waveArtists = nil
	m.wave = true
	m.goPage("wave")
	for _, t := range m.tracks {
		if t.Path != "" || t.StreamURL != "" {
			m.play(t, m.tracks)
			return
		}
	}
	m.notice = localize.Translate("addMusicFirst", m.settings.SnapshotPreferences().Language)
	d.refresh()
}

func (d *desktop) editProfile() {
	cfg := d.m.settings.SnapshotPreferences()
	lang := cfg.Language
	v, ok := d.prompt(lang, localize.Translate("profile", lang), localize.Translate("save", lang), []string{localize.Translate("name", lang)}, []string{cfg.ProfileName})
	if !ok {
		return
	}
	name := profile.LimitName(v[0])
	d.changeSetting(func(s *preferences.Settings) { s.ProfileName = name })
}
func (d *desktop) exportProfile() {
	if d.m.settings.SnapshotPreferences().ProfileName == "" {
		d.m.notice = localize.Translate("noProfile", d.m.settings.SnapshotPreferences().Language)
		d.refresh()
		return
	}
	d.m.exportProfile(func(q profile.EncryptedQR, err error) {
		if err != nil {
			if errors.Is(err, profile.ErrQRTooLarge) {
				d.m.notice = localize.Translate("qrTooLarge", d.m.settings.SnapshotPreferences().Language)
				d.refresh()
				return
			}
			d.m.fail(err)
			return
		}
		if err := d.r.prepareProfileQR(q.Payload); err != nil {
			log.Printf("render profile QR: %v", err)
			d.m.notice = localize.Translate("qrRenderFailed", d.m.settings.SnapshotPreferences().Language)
			d.refresh()
			return
		}
		d.qrPayload = q.Payload
		d.qrCode = q.Code
		d.m.goPage("qr")
	})
}
func (d *desktop) importProfile() {
	lang := d.m.settings.SnapshotPreferences().Language
	payload, _ := walk.Clipboard().Text()
	v, ok := d.prompt(lang, localize.Translate("import", lang), localize.Translate("save", lang), []string{localize.Translate("payload", lang), localize.Translate("code", lang)}, []string{payload, ""})
	if !ok {
		return
	}
	d.applyProfileImport(v[0], v[1], lang)
}

func (d *desktop) applyProfileImport(payload, code, lang string) {
	d.m.importProfile(payload, code, func(err error) {
		if err != nil {
			log.Printf("profile import: %v", err)
			d.m.notice = localize.Translate("invalidTransfer", lang)
			d.refresh()
		} else {
			d.m.goPage("profile")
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
