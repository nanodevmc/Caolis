package com.caolis.android.data

object RecommendationEngine {
    fun rank(
        tracks: List<Track>,
        likedArtists: Set<String>,
        likedGenres: Set<String>,
        artistPlays: Map<String, Int>,
        genrePlays: Map<String, Int>,
        languagePlays: Map<String, Int>,
        trackPlays: Map<String, Int>,
        recentlyPlayed: Set<String>,
        currentTrackId: String?,
        audioProfile: List<Float> = emptyList(),
    ): List<Track> = tracks.sortedWith(
        compareByDescending<Track> { score(it, likedArtists, likedGenres, artistPlays, genrePlays, languagePlays, trackPlays, recentlyPlayed, currentTrackId, audioProfile) }
            .thenBy { it.title.lowercase() },
    )

    private fun score(
        track: Track,
        likedArtists: Set<String>,
        likedGenres: Set<String>,
        artistPlays: Map<String, Int>,
        genrePlays: Map<String, Int>,
        languagePlays: Map<String, Int>,
        trackPlays: Map<String, Int>,
        recentlyPlayed: Set<String>,
        currentTrackId: String?,
        audioProfile: List<Float>,
    ): Int {
        val artist = track.artist.lowercase()
        val genre = track.genre.lowercase()
        val language = track.language.lowercase()
        return bounded(maxOf(track.playCount, trackPlays.getOrDefault(track.id, 0)), 2, 14) -
            bounded(track.skipCount, 4, 24) +
            (if (track.liked) 20 else 0) +
            (if (artist in likedArtists) 10 else 0) + bounded(artistPlays.getOrDefault(artist, 0), 2, 18) +
            (if (genre in likedGenres) 6 else 0) + bounded(genrePlays.getOrDefault(genre, 0), 2, 12) +
            bounded(languagePlays.getOrDefault(language, 0), 3, 21) -
            (if (track.id in recentlyPlayed || track.id == currentTrackId) 15 else 0) +
            acousticSimilarity(track.audioFeatures, audioProfile)
    }

    private fun acousticSimilarity(features: List<Float>, profile: List<Float>): Int {
        if (features.size != AudioFeatureAnalyzer.FEATURE_COUNT || profile.size != features.size) return 0
        var dot = 0.0
        var left = 0.0
        var right = 0.0
        for (index in features.indices) {
            val a = features[index].toDouble()
            val b = profile[index].toDouble()
            dot += a * b
            left += a * a
            right += b * b
        }
        if (left == 0.0 || right == 0.0) return 0
        return ((dot / kotlin.math.sqrt(left * right)).coerceIn(0.0, 1.0) * 24).toInt()
    }

    private fun bounded(count: Int, perPlay: Int, limit: Int): Int = (count.coerceAtLeast(0) * perPlay).coerceAtMost(limit)
}
