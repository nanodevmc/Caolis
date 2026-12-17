package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/logging"
	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var frontend embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	if err := netcache.Configure(filepath.Join(configDir, "Caolis", "cache", "http")); err != nil {
		log.Printf("HTTP cache unavailable: %v", err)
	}
	fileLog, err := logging.Open(filepath.Join(configDir, "Caolis", "logs", "caolis.log"))
	if err != nil {
		log.Fatalf("open application log: %v", err)
	}
	defer fileLog.Close()
	log.SetFlags(0)
	log.SetOutput(fileLog.Writer(os.Stderr))
	log.Print(logging.Line("INFO", "application startup"))
	settings, err := preferences.Open(filepath.Join(configDir, "Caolis", "settings.json"))
	if err != nil {
		log.Fatal(err)
	}
	history, err := listening.Open(filepath.Join(configDir, "Caolis", "listening.json"))
	if err != nil {
		log.Fatal(err)
	}

	catalog := library.NewCatalog()
	queue := player.NewQueue()
	if err := queue.SetVolume(settings.Snapshot().Volume); err != nil {
		log.Fatal(err)
	}
	service := NewAppService(settings, catalog, queue, history, filepath.Join(configDir, "Caolis", "cache", "artwork"))
	service.enablePlaybackSession(filepath.Join(configDir, "Caolis", "playback-session.json"))
	fallback := application.AssetFileServerFS(frontend)

	app := application.New(application.Options{
		Name:        "Caolis",
		Description: "Personal music player",
		Icon:        appIcon,
		Services:    []application.Service{application.NewService(service)},
		Assets: application.AssetOptions{
			Handler: service.onlineHTTP(library.NewMediaHandler(http.Handler(fallback), catalog)),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})
	service.attachApp(app)

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "caolis-main",
		Title:            "Caolis",
		Width:            1240,
		Height:           820,
		MinWidth:         840,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(16, 19, 12),
		URL:              "/",
	})
	miniWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "caolis-mini-player",
		Title:            "Caolis Mini Player",
		Width:            360,
		Height:           204,
		MinWidth:         320,
		MinHeight:        180,
		DisableResize:    true,
		AlwaysOnTop:      true,
		Frameless:        true,
		Windows:          application.WindowsWindow{NonClientRegionSupport: true},
		BackgroundType:   application.BackgroundTypeTransparent,
		Hidden:           true,
		BackgroundColour: application.NewRGB(16, 19, 12),
		URL:              "/?mini=1",
	})
	service.attachWindows(mainWindow, miniWindow)
	mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		if settings.Snapshot().HideToTrayOnClose {
			mainWindow.Hide()
			return
		}
		app.Quit()
	})
	miniWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		miniWindow.Hide()
	})

	tray := app.SystemTray.New().SetIcon(appIcon)
	tray.SetTooltip("Caolis — Personal music player")
	tray.OnClick(service.ToggleMiniPlayer)
	service.attachTray(tray)
	service.updateTrayMenu()

	service.RestoreLibraries()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
