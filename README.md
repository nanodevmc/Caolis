<p align="center">
  <img src="docs/media/caolis-mark.svg" width="80" height="80" alt="Caolis">
</p>

<h1 align="center">Caolis</h1>

<p align="center">
  <strong>Your music, in its own orbit.</strong><br>
  A music player for Windows and Android.
</p>

<p align="center">
  English · <a href="README.ru.md">Русский</a> · In development
</p>

## Listen your way

Caolis brings local music and online discovery into one player. Your library,
likes and listening history stay on your device. My Wave uses that history to
build a continuous mix.

| Listen | Discover | Keep control |
| :--- | :--- | :--- |
| Local files and online sources | Search across your library and available catalogues | Choose an audio output and manage the queue |
| Synced lyrics when available | Artist pages and recommendations | Pick a theme and language |
| Compact and full players | My Wave adapts to listening feedback | Transfer a local profile with a QR code and a separate access code |

Online playback and lyrics depend on the source and region.

## A track to explore

<table>
  <tr>
    <td width="144">
      <img src="docs/media/tracks/all-i-want-for-christmas-is-you-mariah-carey.jpg" width="128" height="128" alt="Merry Christmas album cover">
    </td>
    <td>
      <strong>All I Want for Christmas Is You</strong><br>
      Mariah Carey<br>
      <a href="https://music.apple.com/us/album/all-i-want-for-christmas-is-you/585972750?i=585972803">Open track</a> ·
      <a href="docs/media/tracks/SOURCES.md">Artwork sources</a>
    </td>
  </tr>
</table>

## Under the hood

The shared Go core handles search, recommendations, audio features, lyrics
lookup and encrypted profile transfer. Windows uses a Win32 interface
and miniaudio. Android uses Kotlin, Compose and an AAR generated from the Go core.

## Build and test

Install Go 1.27.3 or newer, a CGO C compiler and Task 3 for Windows builds.
Android builds also need JDK 17, the Android SDK and NDK 27.2.12479018.

```powershell
task shared:test
task test
task build
task installer
task android:test
task android:build
```

Android tasks build the shared library first. On Windows, run Gradle from a
path without Cyrillic characters if the test runner cannot load its classes.
The Android build task produces a debug APK. Production signing needs a
private release key.

## Releases

Update `version.txt` and add a dated entry with `Ru:` and `En:` notes to
`changelog.txt`. Both clients, the installer and the release workflow use these
files. Builds run on pushes and pull requests. Run **Publish release** manually
to publish the matching notes and Windows and Android builds. Android release
signing requires the `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`,
`ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD` repository secrets.

## Privacy

Preferences and listening history are stored locally. Online searches and
playback contact the selected providers. Profile transfer requires the QR
payload and the separate code displayed on the source device.
