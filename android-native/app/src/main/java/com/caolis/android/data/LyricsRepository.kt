package com.caolis.android.data

import com.caolis.core.Core
import org.json.JSONObject

data class TrackLyrics(val text: String)

object LyricsRepository {
    fun get(track: Track): TrackLyrics? {
        val response = Core.lyricsJSON(track.title, track.artist, track.album, track.durationSeconds.toLong())
        if (response == "null") return null
        val json = JSONObject(response)
        if (json.has("error")) error(json.optString("error", "Lyrics lookup failed"))
        val text = json.optString("syncedLyrics").ifBlank { json.optString("plainLyrics") }
        return text.takeIf(String::isNotBlank)?.let(::TrackLyrics)
    }
}
