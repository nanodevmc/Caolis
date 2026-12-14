# Caolis

Caolis is a fast, account-free music player built with Go. It is designed to combine a personal local library with online music sources behind a clean, asynchronous desktop interface.

## Product direction

- Start instantly and keep playback responsive while library scans and online requests run in the background.
- Keep preferences and playlists on the device; do not require an account.
- Support local audio files and legal online sources through separate provider adapters.
- Make the current track, queue, search, library, and playback controls easy to reach.
- Treat provider availability and playback errors as recoverable states.

## Initial milestones

1. Establish the desktop shell, player service, settings persistence, and automated tests.
2. Add local library import, metadata, playlists, queue, and playback controls.
3. Add online provider search and streaming through documented, permitted APIs.
4. Polish preferences, keyboard controls, artwork, packaging, and release builds.

## Development

The desktop application uses Go for the player and application services, with a web UI hosted in the operating system's WebView. See `go.mod` and the generated frontend package scripts for the exact commands after scaffolding.

## Privacy

The account-free design keeps preferences and library state local by default. Online providers may have their own terms and privacy policies; provider support will be documented individually.
