package com.caolis.android.data

import com.caolis.core.Core
import org.json.JSONArray
import org.json.JSONObject
import java.nio.ByteBuffer
import java.nio.ByteOrder

object RecommendationEngine {
    private const val FEATURE_RECORD_BYTES = 4 + AudioFeatureAnalyzer.FEATURE_COUNT * 4

    internal fun featureBytes(tracks: List<Track>): ByteArray {
        fun valid(track: Track) = track.audioFeatures.size == AudioFeatureAnalyzer.FEATURE_COUNT &&
            track.audioFeatures.all { it.isFinite() && it in 0f..1f }
        val count = tracks.count(::valid)
        val bytes = ByteArray(Math.multiplyExact(count, FEATURE_RECORD_BYTES))
        val buffer = ByteBuffer.wrap(bytes).order(ByteOrder.LITTLE_ENDIAN)
        tracks.forEachIndexed { index, track ->
            if (valid(track)) {
                buffer.putInt(index)
                for (value in track.audioFeatures) buffer.putFloat(value)
            }
        }
        return bytes
    }

    /** Resolve liked metadata in one pass, even for large libraries. */
    fun likedPreferences(tracks: List<Track>, likedIds: Set<String>, credits: List<TrackCredit> = emptyList()): Pair<Set<String>, Set<String>> {
        val artists = mutableSetOf<String>()
        val genres = mutableSetOf<String>()
        for (track in tracks) {
            if (track.id !in likedIds) continue
            track.artist.trim().lowercase().takeIf(String::isNotEmpty)?.let(artists::add)
            track.genre.trim().lowercase().takeIf(String::isNotEmpty)?.let(genres::add)
        }
        for (credit in credits) {
            credit.artist.trim().lowercase().takeIf(String::isNotEmpty)?.let(artists::add)
            credit.genre.trim().lowercase().takeIf(String::isNotEmpty)?.let(genres::add)
        }
        return artists to genres
    }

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
        dislikedTracks: List<Track> = emptyList(),
    ): List<Track> {
        val dislikedIds = dislikedTracks.mapTo(mutableSetOf(), Track::id)
        val candidates = tracks.filterNot { it.id in dislikedIds }
        if (candidates.isEmpty()) return emptyList()
        val trackJSON = JSONArray().apply {
            candidates.forEach { track ->
                put(
                    JSONObject()
                        .put("id", track.id)
                        .put("title", track.title)
                        .put("artist", track.artist)
                        .put("genre", track.genre)
                        .put("language", track.language)
                        .put("liked", track.liked)
                        .put("playCount", track.playCount)
                        .put("skipCount", track.skipCount),
                )
            }
        }
        val input = JSONObject()
            .put("tracks", trackJSON)
            .put("dislikedTracks", JSONArray().apply {
                dislikedTracks.forEach { track ->
                    put(JSONObject().put("id", track.id).put("artist", track.artist)
                        .put("genre", track.genre).put("language", track.language))
                }
            })
            .put(
                "signals",
                JSONObject()
                    .put("preferredArtists", JSONArray(likedArtists.map(String::lowercase)))
                    .put("preferredGenres", JSONArray(likedGenres.map(String::lowercase)))
                    .put("artistPlayCounts", JSONObject(artistPlays.mapKeys { it.key.lowercase() }))
                    .put("genrePlayCounts", JSONObject(genrePlays.mapKeys { it.key.lowercase() }))
                    .put("languagePlayCounts", JSONObject(languagePlays))
                    .put("trackPlayCounts", JSONObject(trackPlays))
                    .put("recentlyPlayed", JSONArray(recentlyPlayed))
                    .put("currentTrack", currentTrackId)
                    .put("audioProfile", JSONArray(audioProfile)),
            )
        val response = Core.rankTrackIDsWithFeaturesJSON(input.toString(), featureBytes(candidates))
        if (response.startsWith("{")) {
            val error = JSONObject(response).optString("error", "Recommendation ranking failed")
            throw IllegalStateException(error)
        }
        val byId = candidates.associateBy(Track::id)
        val order = JSONArray(response)
        return buildList(order.length()) {
            for (index in 0 until order.length()) {
                val rankedId = order.optString(index)
                byId[rankedId]?.let(::add)
            }
        }
    }
}
