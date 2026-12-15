package com.caolis.android.data

import org.json.JSONArray
import org.json.JSONObject
import java.util.Base64

data class ProfileTransfer(
    val profileName: String,
    val preferredArtists: Set<String>,
    val preferredGenres: Set<String>,
    val artistPlays: Map<String, Int>,
    val genrePlays: Map<String, Int>,
    val languagePlays: Map<String, Int>,
    val audioFeatures: List<Float>,
)

object ProfileTransferCodec {
    private const val PREFIX = "caolis-profile:v1:"
    private const val SCHEMA = "caolis-profile/v1"
    private const val MAX_QR_BYTES = 12_000

    fun encode(profile: ProfileTransfer): String {
        val json = JSONObject()
            .put("schema", SCHEMA)
            .put("profileName", profile.profileName.take(48))
            .put("preferredArtists", JSONArray(profile.preferredArtists.take(64)))
            .put("preferredGenres", JSONArray(profile.preferredGenres.take(64)))
            .put("artistPlays", JSONObject(profile.artistPlays.entries.take(64).associate { it.toPair() }))
            .put("genrePlays", JSONObject(profile.genrePlays.entries.take(64).associate { it.toPair() }))
            .put("languagePlays", JSONObject(profile.languagePlays.entries.take(32).associate { it.toPair() }))
            .put("audioFeatures", JSONArray(profile.audioFeatures.takeIf { it.size == AudioFeatureAnalyzer.FEATURE_COUNT } ?: emptyList<Float>()))
        val bytes = json.toString().toByteArray(Charsets.UTF_8)
        return PREFIX + Base64.getUrlEncoder().withoutPadding().encodeToString(bytes)
    }

    fun decode(value: String): ProfileTransfer? = runCatching {
        require(value.length <= MAX_QR_BYTES)
        require(value.startsWith(PREFIX))
        val bytes = Base64.getUrlDecoder().decode(value.removePrefix(PREFIX))
        val json = JSONObject(bytes.toString(Charsets.UTF_8))
        require(json.optString("schema") == SCHEMA)
        ProfileTransfer(
            profileName = json.optString("profileName").take(48),
            preferredArtists = readSet(json.optJSONArray("preferredArtists"), 64),
            preferredGenres = readSet(json.optJSONArray("preferredGenres"), 64),
            artistPlays = readCounts(json.optJSONObject("artistPlays"), 64),
            genrePlays = readCounts(json.optJSONObject("genrePlays"), 64),
            languagePlays = readCounts(json.optJSONObject("languagePlays"), 32),
            audioFeatures = readFeatures(json.optJSONArray("audioFeatures")),
        )
    }.getOrNull()

    private fun readSet(array: JSONArray?, max: Int): Set<String> = buildSet {
        if (array == null) return@buildSet
        for (index in 0 until minOf(array.length(), max)) {
            array.optString(index).trim().takeIf { it.isNotEmpty() && it.length <= 100 }?.let(::add)
        }
    }

    private fun readCounts(json: JSONObject?, max: Int): Map<String, Int> {
        if (json == null) return emptyMap()
        val result = mutableMapOf<String, Int>()
        val keys = json.keys()
        while (keys.hasNext() && result.size < max) {
            val originalKey = keys.next().trim()
            val key = originalKey.lowercase()
            val count = json.optInt(originalKey, 0).coerceIn(0, 1_000_000)
            if (key.isNotEmpty() && key.length <= 100 && count > 0) result[key] = count
        }
        return result
    }

    private fun readFeatures(array: JSONArray?): List<Float> {
        if (array == null || array.length() != AudioFeatureAnalyzer.FEATURE_COUNT) return emptyList()
        return List(array.length()) { array.optDouble(it, 0.0).toFloat().coerceIn(0f, 1f) }
    }
}
