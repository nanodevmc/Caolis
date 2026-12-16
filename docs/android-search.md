# Android search and playback

The Search tab combines the selected local music folder with results from
Audius, Internet Archive, Wikimedia Commons, Deezer and Apple Music. Results
appear as each source responds. A failure from one source does not hide the
others. Duplicate titles by the same artist are combined, with playable local
files preferred.

Audius streams publicly available, ungated tracks through its API. Internet
Archive and Commons results include streams for files with suitable Creative
Commons or public-domain metadata. Deezer and Apple Music results open their
catalog pages. Caolis does not download or stream their recordings. Availability
and rights can vary by region and source.

Tap an artist name to see a Wikipedia summary and the matching tracks found
in the local library and online. Wikipedia summaries link back to the article.
Search queries are sent to the relevant catalog services. Artist lookups also
contact Wikipedia.

The full player can be dismissed with the back button or a downward swipe.
Android media controls use the active queue and artwork supplied to Media3.
The seek bar applies a seek when the drag ends. Device volume remains under
Android's system volume controls.

Lyrics are looked up in LRCLIB, with a plain-text fallback through Lyrics.ovh.
The lyrics dialog lets you edit the title and artist. Synchronized lines are
shown when available. External services can be unavailable or lack a match.

Run the optional live catalog checks with
`$env:CAOLIS_LIVE_TEST='1'; go test ./internal/online -run TestLiveCatalogSources -count=1 -v`.
Ordinary Go tests use local HTTP servers and require no network.
