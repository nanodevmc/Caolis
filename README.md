<p align="center">
  <img src="docs/media/caolis-mark.svg" width="84" alt="Caolis sound mark">
</p>

<h1 align="center">Caolis</h1>

<p align="center"><strong>Your music, in its own orbit.</strong><br>
A fast desktop player for your library, your preferences, and the music you choose to discover.</p>

<p align="center">
  <a href="README.ru.md">Русская версия</a> · <strong>English</strong> · In development
</p>

<p align="center">
  <img src="docs/media/caolis-hero.svg" width="100%" alt="Original Caolis artwork: a dark listening space with a lime sound ribbon and compact player card">
</p>

**Music example:** [ДИНАСТИЯ by VILLIAN and madk1d](https://www.youtube.com/watch?v=p-LBiCtzXu0) reached No. 1 on the Yandex Music Russia chart on 13 December 2026, according to this [chart archive](https://notabit.top/yandex/ru/chart/2026-12/). The artwork in the mock player is an original Caolis concept, not the song's official release cover.

## The idea

Caolis brings a personal music library and online discovery into one desktop player, without making an account the price of entry. Playback stays responsive while search, library work, and recommendations run asynchronously in the background.

The app is being built in Go with a native WebView shell. The visual direction uses a dark, lime-toned Material 3 palette, clear typography, and Google Material Symbols instead of emoji.

The original Caolis mark is available as [SVG](docs/media/caolis-mark.svg), [PNG](docs/media/caolis-mark.png), [JPG](docs/media/caolis-mark.jpg), and [ICO](docs/media/caolis-mark.ico).

## What Caolis is being built to do

| Area | Direction |
| :--- | :--- |
| **Listen** | Local tracks and online sources through separate provider adapters |
| **Discover** | Search, recommendations, and a queue that stays under your control |
| **Personalise** | Local preferences, playlists, and listening context without a required account |
| **Stay close** | Hide the main window to the system tray and open a compact mini-player with configurable quick actions |
| **Keep focused** | When the main window is hidden, keep playback and the recommendation work needed for the current session active |

Provider integrations will use documented interfaces and respect each service's playback and content rules. Availability depends on the provider and region.

## Product map

Caolis is in active development. This map describes the intended product, not a claim that every feature is already shipped.

- [ ] Desktop shell, dark lime theme, and Material Symbols
- [ ] Account-free preferences and local data storage
- [ ] Local library, metadata, playlists, and asynchronous scanning
- [ ] Playback queue, transport controls, and media-key support
- [ ] System tray mode and configurable mini-player
- [ ] Search and recommendations
- [ ] Online provider adapters
- [ ] Automated tests and release builds

## Technical direction

- **Go** for application services, playback orchestration, persistence, search, and recommendations.
- **Wails 3** for the native desktop shell, window lifecycle, and system tray integration.
- **Material 3** principles for the interface, with a custom dark lime palette and locally bundled Google Material Symbols.
- **Asynchronous work** for network requests, library indexing, metadata lookup, and recommendation updates.
- **Local-first data** for preferences and personal collections, with no mandatory account.

## Build from source

The development environment requires Go 1.26 or newer, Node.js, and the Wails 3 CLI. Windows 10/11 also needs the WebView2 Runtime, which is usually already installed.

```powershell
go test ./...
wails3 build
```

The project is still being scaffolded; exact development scripts will be added with the first runnable application milestone.

## Tests

Tests are part of the development workflow. Run the Go test suite from the repository root:

```powershell
go test ./...
```

## Privacy by default

Preferences and library state are intended to stay on the device. Online sources may process requests according to their own terms and privacy policies; each integration will be documented as it is added.

## Project status

Caolis is a new project and does not have release downloads yet. Feature availability, supported platforms, and setup instructions will be updated as working milestones land.
