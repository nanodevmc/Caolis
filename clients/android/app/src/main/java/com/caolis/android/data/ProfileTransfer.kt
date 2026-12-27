package com.caolis.android.data

import com.caolis.core.Core
import org.json.JSONArray
import org.json.JSONObject

internal fun String.limitProfileName(): String =
    if (codePointCount(0, length) > 48) substring(0, offsetByCodePoints(0, 48)) else this

data class ProfileTransfer(
    val profileName: String,
    val preferredArtists: Set<String>,
    val preferredGenres: Set<String>,
    val artistPlays: Map<String, Int>,
    val genrePlays: Map<String, Int>,
    val languagePlays: Map<String, Int>,
    val audioFeatures: List<Float>,
    val artistRatings: Map<String, Int> = emptyMap(),
)

object ProfileTransferCodec {
    fun codeLength(value: String): Int? = when {
        value.startsWith("caolis-profile:v3:") -> 16
        value.startsWith("caolis-profile:v2:") -> 8
        else -> null
    }

    data class EncryptedQr(val payload: String, val code: String)

    fun encryptPayload(profileJSON: String): EncryptedQr {
        val response = JSONObject(Core.encryptProfileJSON(profileJSON))
        if (response.has("error")) error(response.optString("error", "Profile encryption failed"))
        return EncryptedQr(response.optString("payload"), response.optString("code"))
    }

    fun encode(profile: ProfileTransfer): String {
        val json = JSONObject()
            .put("profileName", profile.profileName)
            .put("artistRatings", JSONObject(profile.artistRatings as Map<*, *>))
            .put("preferredArtists", JSONArray(profile.preferredArtists))
            .put("preferredGenres", JSONArray(profile.preferredGenres))
            .put("artistPlays", JSONObject(profile.artistPlays))
            .put("genrePlays", JSONObject(profile.genrePlays))
            .put("languagePlays", JSONObject(profile.languagePlays))
            .put("audioFeatures", JSONArray(profile.audioFeatures))
        val normalized = Core.normalizeProfileJSON(json.toString())
        if (normalized.startsWith("{")) {
            val response = JSONObject(normalized)
            if (response.has("error")) error(response.optString("error", "Invalid profile"))
        }
        return normalized
    }

    fun decode(value: String, code: String = ""): ProfileTransfer? = runCatching {
        val digits = requireNotNull(codeLength(value))
        require(code.length == digits && code.all { it in '0'..'9' })
        val normalized = Core.decryptProfileQR(value, code)
        if (normalized.startsWith("{")) {
            val response = JSONObject(normalized)
            require(!response.has("error")) { response.optString("error") }
        }
        val json = JSONObject(normalized)
        ProfileTransfer(
            profileName = json.optString("profileName").limitProfileName(),
            artistRatings = readRatings(json.optJSONObject("artistRatings")),
            preferredArtists = readSet(json.optJSONArray("preferredArtists")),
            preferredGenres = readSet(json.optJSONArray("preferredGenres")),
            artistPlays = readCounts(json.optJSONObject("artistPlays")),
            genrePlays = readCounts(json.optJSONObject("genrePlays")),
            languagePlays = readCounts(json.optJSONObject("languagePlays")),
            audioFeatures = json.optJSONArray("audioFeatures")?.let { values ->
                List(values.length()) { values.optDouble(it, 0.0).toFloat() }
            }.orEmpty(),
        )
    }.getOrNull()

    private fun readSet(array: JSONArray?): Set<String> = buildSet {
        if (array == null) return@buildSet
        for (index in 0 until array.length()) {
            array.optString(index).takeIf(String::isNotBlank)?.let(::add)
        }
    }

    private fun readRatings(json: JSONObject?): Map<String, Int> = buildMap {
        if (json != null) {
            val keys = json.keys()
            while (keys.hasNext()) {
                val key = keys.next()
                val value = json.optInt(key)
                if (key.isNotBlank() && (value == 1 || value == -1)) put(key.trim().lowercase(), value)
            }
        }
    }

    private fun readCounts(json: JSONObject?): Map<String, Int> {
        if (json == null) return emptyMap()
        val result = mutableMapOf<String, Int>()
        val keys = json.keys()
        while (keys.hasNext()) {
            val originalKey = keys.next().trim()
            val count = json.optInt(originalKey, 0)
            if (originalKey.isNotEmpty() && count > 0) result[originalKey] = count
        }
        return result
    }
}
