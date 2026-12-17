<p align="center">
  <img src="docs/media/caolis-mark.svg" width="84" alt="Caolis sound mark">
</p>

<h1 align="center">Caolis</h1>

<p align="center">Your music, in its own orbit.<br>
A fast desktop player for your library, your preferences, and the music you choose to discover.</p>

<p align="center">
  <a href="README.ru.md">Русская версия</a> · English · In development
</p>

<p align="center">
  <img src="docs/media/tracks/all-i-want-for-christmas-is-you-mariah-carey.jpg" width="100%" alt="Original Merry Christmas album cover by Mariah Carey">
</p>

Music example: [All I Want for Christmas Is You by Mariah Carey](https://music.apple.com/us/album/all-i-want-for-christmas-is-you/585972750?i=585972803) is No. 1 on the Billboard Hot 100 for 9–15 December 2026, according to [Official Charts](https://www.officialcharts.com/charts/billboard-hot-100-chart/). This is the original artwork for *Merry Christmas*, the album containing the song. [Open the Caolis SVG player mockup](docs/media/caolis-hero.svg). Image attribution is in [track-cover sources](docs/media/tracks/SOURCES.md).

## The idea

Caolis brings a personal music library and online discovery into one desktop player, without making an account the price of entry. Playback stays responsive while search, library work, and recommendations run asynchronously in the background.

The Windows app is available as a [native Go client](clients/windows-native/) using Win32 and miniaudio. The WebView desktop shell remains available. The visual direction uses a dark, lime-toned Material 3 palette, clear typography, and Google Material Symbols.

The interface defaults to English and includes a complete Russian translation; the language can be changed in settings.

The original Caolis mark is available as [SVG](docs/media/caolis-mark.svg), [PNG](docs/media/caolis-mark.png), [JPG](docs/media/caolis-mark.jpg), and [ICO](docs/media/caolis-mark.ico).

## What Caolis is being built to do

| Area | Direction |
| :--- | :--- |
| Listen | Local tracks and online sources through separate provider adapters |
| Discover | Search, local recommendations, and My Wave: a continuous mix that loops through tracks picked for your listening history |
| Personalise | Local preferences, playlists, and listening history that helps recommendations learn your tastes, including music languages, without a required account |
| Stay close | Hide the main window to the system tray and open a compact mini-player with configurable quick actions |
| Keep focused | When the main window is hidden, keep playback and the recommendation work needed for the current session active |

Provider integrations will use documented interfaces and respect each service's playback and content rules. Availability depends on the provider and region.

## Product map

Caolis is in active development. This map describes the intended product, not a claim that every feature is already shipped.

My Wave is available in the desktop and native Android clients. It ranks the local library from listening history, likes, and audio analysis, then plays the mix continuously.

- [ ] Desktop shell, dark lime theme, and Material Symbols
- [ ] Account-free preferences and local data storage
- [ ] Local library, metadata, playlists, and asynchronous scanning
- [ ] Playback queue, transport controls, and media-key support
- [ ] System tray mode and configurable mini-player
- [ ] Search and recommendations
- [ ] Local listening signals for recommendation tuning, including most-played languages
- [ ] Online provider adapters
- [ ] Automated tests and release builds

Android combines local tracks with five online sources. See [Android search and playback](docs/android-search.md) for source availability, artist pages, and lyrics.

## Technical direction

- One Go core (`internal/`) owns shared search, recommendation ranking, audio feature transforms, lyrics lookup, and profile transfer encryption. The Windows client uses these packages directly; Android calls the same implementation through the generated `mobile/core` AAR.
- Keep platform adapters in each shell only where the operating system requires them: Android media decoding, storage permissions, playback, and UI remain Kotlin; Windows windows, tray, and native file access remain in the desktop shell.
- Build the Android bridge with `powershell -ExecutionPolicy Bypass -File android-native/build-core.ps1` before the Gradle build. `android-native/app/libs/caolis-core.aar` is a local build artifact.
- Wails 3 for the native desktop shell, window lifecycle, and system tray integration.
- Material 3 principles for the interface, with a custom dark lime palette and locally bundled Google Material Symbols.
- Asynchronous work for network requests, library indexing, metadata lookup, and recommendation updates.
- Local-first data for preferences and personal collections, with no mandatory account.

## Build from source

For the native Windows client, install Go 1.27.3 or newer and a CGO C compiler, then run `powershell -ExecutionPolicy Bypass -File clients/windows-native/scripts/build.ps1`. The executable is written to `clients/windows-native/build/`.

The desktop development environment requires Go 1.26 or newer, Node.js, and the Wails 3 CLI. Android additionally requires JDK 17, the Android SDK, and NDK 27.2.12479018. Windows 10/11 also needs the WebView2 Runtime, which is usually already installed.

```powershell
go test ./...
wails3 build
```

Build the Android bridge with `powershell -ExecutionPolicy Bypass -File android-native/build-core.ps1`, then run `android-native\gradlew.bat testDebugUnitTest assembleDebug` from an ASCII path on Windows. For a temporary release APK, run `gradlew.bat assembleRelease -PcaolisTemporarySigning=true` in `android-native`. This uses the local debug key; production builds need a private release key.

## Tests

Tests are part of the development workflow. Run the Go test suite from the repository root:

```powershell
go test ./...
```

The native client is a nested module. Run its tests with `task native:test` on Windows.

## Privacy by default

Preferences and library state are intended to stay on the device. Online sources may process requests according to their own terms and privacy policies; each integration will be documented as it is added.

## Project status

Caolis is a new project and does not have release downloads yet. Feature availability, supported platforms, and setup instructions will be updated as working milestones land.
