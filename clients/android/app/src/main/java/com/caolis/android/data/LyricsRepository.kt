package com.caolis.android.data

import com.caolis.core.Core
import org.json.JSONObject

data class TrackLyrics(val text: String, val source: String)

object LyricsRepository {
    fun get(title: String, artist: String, album: String, duration: Int): TrackLyrics? {
        val response = Core.lyricsJSON(title, artist, album, duration.toLong())
        if (response == "null") return null
        val json = JSONObject(response)
        if (json.has("error")) error(json.optString("error", "Lyrics lookup failed"))
        val text = json.optString("syncedLyrics").ifBlank { json.optString("plainLyrics") }
        return text.takeIf(String::isNotBlank)?.let { TrackLyrics(it, json.optString("source", "LRCLIB")) }
    }
}
