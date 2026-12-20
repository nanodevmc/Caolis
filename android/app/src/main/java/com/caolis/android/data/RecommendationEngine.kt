package com.caolis.android.data

import com.caolis.core.Core
import org.json.JSONArray
import org.json.JSONObject
import java.nio.ByteBuffer
import java.nio.ByteOrder

object RecommendationEngine {
    data class Reason(val kind: String, val value: String = "", val count: Int = 0)

    fun advanceWaveArtists(previous: List<String>, current: Track): List<String> {
        val names = current.artistNames.distinctBy { it.trim().lowercase() }
        return if (previous.isNotEmpty()) previous.toList() else names
    }

    fun discoverySeeds(tracks: List<Track>, plays: Map<String, Int>, current: Track? = null, ratings: Map<String, Int> = emptyMap()): List<String> {
        val names = linkedMapOf<String, String>()
        val currentNames = current?.artistNames.orEmpty()
        val liked = ratings.filterValues { it == 1 }.keys.sorted()
        val limit = (maxOf(5, currentNames.size) + liked.size).coerceAtMost(20)
        fun add(name: String) {
            val key = name.trim().lowercase()
            if (key.isNotEmpty() && names.size < limit) names.putIfAbsent(key, name.trim())
        }
        currentNames.forEach(::add)
        val heard = plays.entries.filter { it.value > 0 }.sortedWith(compareByDescending<Map.Entry<String, Int>> { it.value }.thenBy { it.key })
        heard.firstOrNull()?.let { splitArtists(it.key).forEach(::add) }
        liked.forEach(::add)
        tracks.take(128).forEach { it.artistNames.drop(1).forEach(::add) }
        heard.forEach { splitArtists(it.key).forEach(::add) }
        tracks.take(128).forEach { it.artistNames.forEach(::add) }
        return names.values.toList()
    }

    fun mergeCandidates(local: List<Track>, discovered: List<Track>): List<Track> {
        if (discovered.isEmpty()) return local
        val ids = local.mapTo(mutableSetOf(), Track::id)
        fun song(track: Track) = track.displayTitle.trim().lowercase() + "|" + track.artistNames.firstOrNull().orEmpty().lowercase()
        val songs = local.mapTo(mutableSetOf(), ::song)
        return local + discovered.filter { ids.add(it.id) && songs.add(song(it)) }
    }

    fun soundMatches(track: List<Float>, profile: List<Float>): Boolean {
        if (track.size != AudioFeatureAnalyzer.FEATURE_COUNT || profile.size != track.size) return false
        var dot = 0.0; var left = 0.0; var right = 0.0
        for (i in track.indices) {
            val a = track[i].toDouble(); val b = profile[i].toDouble()
            if (!a.isFinite() || !b.isFinite() || a !in 0.0..1.0 || b !in 0.0..1.0) return false
            dot += a * b; left += a * a; right += b * b
        }
        return left > 0 && right > 0 && dot / kotlin.math.sqrt(left * right) * 24 >= 1
    }

    fun explain(track: Track, likedArtists: Set<String>, likedGenres: Set<String>,
        artistPlays: Map<String, Int>, genrePlays: Map<String, Int>, languagePlays: Map<String, Int>,
        soundMatches: Boolean = false): List<Reason> = buildList {
        if (track.liked) add(Reason("liked"))
        val artists = likedArtists.mapTo(mutableSetOf()) { it.trim().lowercase() }
        val plays = artistPlays.mapKeys { it.key.trim().lowercase() }
        for (artist in track.artistNames) {
            val key = artist.trim().lowercase()
            if (key in artists) add(Reason("artistPreferred", artist))
            val count = plays[key] ?: 0
            if (count > 0) add(Reason("artistPlays", artist, count))
        }
        val genre = track.genre.trim().lowercase()
        if (genre.isNotEmpty() && likedGenres.any { it.trim().lowercase() == genre }) add(Reason("genrePreferred", track.genre))
        val genreCount = genrePlays.entries.filter { it.key.trim().lowercase() == genre }.sumOf { it.value }
        if (genre.isNotEmpty() && genreCount > 0) add(Reason("genrePlays", track.genre, genreCount))
        val language = track.language.trim().lowercase()
        val languageCount = languagePlays.entries.filter { it.key.trim().lowercase() == language }.sumOf { it.value }
        if (language.isNotEmpty() && languageCount > 0) add(Reason("languagePlays", track.language, languageCount))
        if (soundMatches) add(Reason("sound"))
        if (isEmpty()) add(Reason("discovery"))
    }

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
            track.artistNames.forEach { it.trim().lowercase().takeIf(String::isNotEmpty)?.let(artists::add) }
            track.genre.trim().lowercase().takeIf(String::isNotEmpty)?.let(genres::add)
        }
        for (credit in credits) {
            splitArtists(credit.artist).forEach { it.lowercase().let(artists::add) }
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
        currentArtists: List<String> = emptyList(),
        artistRatings: Map<String, Int> = emptyMap(),
        earlySkips: EarlySkipSignals = EarlySkipSignals(),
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
                        .put("artists", JSONArray(track.artistNames))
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
                        .put("artists", JSONArray(track.artistNames)).put("genre", track.genre).put("language", track.language))
                }
            })
            .put(
                "signals",
                JSONObject()
                    .put("artistRatings", JSONObject(artistRatings as Map<*, *>))
                    .put("earlyTrackSkips", JSONObject(earlySkips.tracks as Map<*, *>))
                    .put("earlyGenreSkips", JSONObject(earlySkips.genres as Map<*, *>))
                    .put("earlyArtistSkips", JSONObject(earlySkips.artists as Map<*, *>))
                    .put("preferredArtists", JSONArray(likedArtists.map(String::lowercase)))
                    .put("preferredGenres", JSONArray(likedGenres.map(String::lowercase)))
                    .put("artistPlayCounts", JSONObject(artistPlays.mapKeys { it.key.lowercase() }))
                    .put("genrePlayCounts", JSONObject(genrePlays.mapKeys { it.key.lowercase() }))
                    .put("languagePlayCounts", JSONObject(languagePlays))
                    .put("trackPlayCounts", JSONObject(trackPlays))
                    .put("recentlyPlayed", JSONArray(recentlyPlayed))
                    .put("currentTrack", currentTrackId)
                    .put("currentArtists", JSONArray(currentArtists))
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
