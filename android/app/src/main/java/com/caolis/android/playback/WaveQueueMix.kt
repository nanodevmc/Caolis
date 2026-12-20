package com.caolis.android.playback

import androidx.media3.common.MediaItem
import com.caolis.android.data.RecommendationEngine
import com.caolis.android.data.SettingsStore
import com.caolis.android.data.Track
import com.caolis.android.data.withCleanArtistSlashes

internal object WaveQueueMix {
    fun track(item: MediaItem, liked: Set<String>): Track {
        val metadata = item.mediaMetadata
        val extras = metadata.extras
        return Track(
            id = item.mediaId, title = metadata.title?.toString().orEmpty(),
            artist = metadata.artist?.toString().orEmpty(),
            artists = extras?.getStringArrayList("artists").orEmpty(),
            album = metadata.albumTitle?.toString().orEmpty(),
            genre = extras?.getString("genre").orEmpty(),
            language = extras?.getString("language").orEmpty(),
            durationSeconds = extras?.getInt("durationSeconds") ?: 0,
            mediaUri = extras?.getString("mediaUri").orEmpty(),
            preview = extras?.getBoolean("preview") == true, liked = item.mediaId in liked,
        ).withCleanArtistSlashes()
    }

    fun order(current: MediaItem, upcoming: List<MediaItem>, store: SettingsStore, artistsInWave: List<String>): List<String> {
        val liked = store.likedIds()
        val currentTrack = track(current, liked)
        val tracks = upcoming.map { track(it, liked) }
        val history = store.listeningCounts(emptyList())
        val (artists, genres) = RecommendationEngine.likedPreferences(tracks, liked, store.likedCredits())
        fun combine(a: Map<String, Int>, b: Map<String, Int>) =
            (a.keys + b.keys).associateWith { ((a[it] ?: 0).toLong() + (b[it] ?: 0)).coerceAtMost(1_000_000L).toInt() }
        return RecommendationEngine.rank(
            tracks, store.preferredArtists() + artists, store.preferredGenres() + genres,
            combine(store.artistPlays(), history.artists), combine(store.genrePlays(), history.genres),
            combine(store.languagePlays(), history.languages), store.playCounts(), emptySet(),
            currentTrack.id, store.audioProfile(), store.dislikedTracks(), artistsInWave, store.artistRatings(), store.earlySkipSignals(),
        ).map(Track::id)
    }
}
