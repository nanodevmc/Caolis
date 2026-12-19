# Network cache and online sources

Caolis stores public catalog responses and lyrics in a bounded HTTP cache on Windows and Android. The cache respects `no-store`, `no-cache`, `private`, and response freshness limits. Requests with credentials or byte ranges bypass this cache. Artwork on Android uses Coil's disk cache. Windows proxies supported artwork hosts through the same HTTP cache.

Android caches eligible Internet Archive and Wikimedia Commons audio through Media3, with a 512 MiB least-recently-used limit. Windows caches complete eligible streams up to 300 MiB each. Partial downloads are discarded on Windows. Preview streams and local files bypass the audio cache. The shared HTTP cache is limited to 128 MiB and the Android image cache to 96 MiB.

While a track plays, Caolis also starts loading the next three tracks in queue order. As playback advances, completed and active downloads are reused and the window is filled with the next track. Changing the queue, shuffle or repeat updates the window. Pausing or leaving playback cancels unused downloads. Android keeps temporary buffers for other playable online sources in a separate 128 MiB least-recently-used cache.

Windows cache files live under `%APPDATA%\Caolis\cache`. Android cache files live under the app's private `cache` directory. Android may remove these files when storage is low.

Search includes Zaycev, Audius, Internet Archive, and Wikimedia Commons. Zaycev playback resolves the public player's audio URL when a track is opened. Preview-only and catalog-only providers are excluded. Tracks shorter than 35 seconds are hidden from the library and search without deleting local files. When duration is initially unknown, the player checks it after preparation. Lyrics are looked up using LRCLIB, public lyrics on matching Zaycev pages, and Lyrics.ovh. Provider availability and regional restrictions can affect results.

Playback fades in and out over 1.5 seconds. Android analyzes PCM buffers as they arrive, with a 2.5 ms minimum interval between waveform updates. Drawing follows the display refresh rate.
