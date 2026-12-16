package com.caolis.android.data

import com.caolis.core.Core
import org.json.JSONArray
import org.json.JSONObject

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
                        .put("album", track.album)
                        .put("genre", track.genre)
                        .put("language", track.language)
                        .put("durationSeconds", track.durationSeconds)
                        .put("source", track.source)
                        .put("liked", track.liked)
                        .put("playCount", track.playCount)
                        .put("skipCount", track.skipCount)
                        .put("audioFeatures", JSONArray(track.audioFeatures)),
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
                    .put("languagePlayCounts", JSONObject(languagePlays.mapKeys { it.key.lowercase() }))
                    .put("trackPlayCounts", JSONObject(trackPlays))
                    .put("recentlyPlayed", JSONArray(recentlyPlayed))
                    .put("currentTrack", currentTrackId)
                    .put("audioProfile", JSONArray(audioProfile)),
            )
        val response = Core.rankTracksJSON(input.toString())
        if (response.startsWith("{")) {
            val error = JSONObject(response).optString("error", "Recommendation ranking failed")
            throw IllegalStateException(error)
        }
        val byId = candidates.associateBy(Track::id)
        val order = JSONArray(response)
        return buildList(order.length()) {
            for (index in 0 until order.length()) {
                val rankedId = order.optJSONObject(index)?.optString("id") ?: continue
                byId[rankedId]?.let(::add)
            }
        }
    }
}
