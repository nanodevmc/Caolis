package com.caolis.android.data

import android.net.Uri
import org.json.JSONObject
import org.json.JSONArray
import java.net.HttpURLConnection
import java.net.URL

data class TrackLyrics(val text: String)

object LyricsRepository {
    fun get(track: Track): TrackLyrics? {
        val query = Uri.parse("https://lrclib.net/api/get").buildUpon()
            .appendQueryParameter("track_name", track.title)
            .appendQueryParameter("artist_name", track.artist)
            .apply {
                if (track.album.isNotBlank()) appendQueryParameter("album_name", track.album)
                if (track.durationSeconds > 0) appendQueryParameter("duration", track.durationSeconds.toString())
            }
            .build()
        record(query.toString())?.let(::lyrics)?.takeIf(String::isNotBlank)?.let { return TrackLyrics(it) }
        val search = Uri.parse("https://lrclib.net/api/search").buildUpon()
            .appendQueryParameter("q", "${track.artist} ${track.title}")
            .build()
        val results = JSONArray(read(search.toString()))
        val title = normalize(track.title)
        val artist = normalize(track.artist)
        for (index in 0 until results.length()) {
            val candidate = results.optJSONObject(index) ?: continue
            val candidateTitle = normalize(candidate.optString("trackName"))
            val candidateArtist = normalize(candidate.optString("artistName"))
            if (candidateTitle != title && !candidateTitle.contains(title) && !title.contains(candidateTitle)) continue
            if (artist.isNotEmpty() && candidateArtist != artist && !candidateArtist.contains(artist) && !artist.contains(candidateArtist)) continue
            lyrics(candidate).takeIf(String::isNotBlank)?.let { return TrackLyrics(it) }
        }
        return null
    }

    private fun record(address: String): JSONObject? = runCatching { JSONObject(read(address)) }.getOrNull()

    private fun read(address: String): String {
        val connection = URL(address).openConnection() as HttpURLConnection
        connection.connectTimeout = 8_000
        connection.readTimeout = 8_000
        connection.setRequestProperty("User-Agent", "Caolis Android/0.1 (+https://github.com/nanodevmc/Caolis)")
        return try {
            if (connection.responseCode !in 200..299) error("LRCLIB HTTP ${connection.responseCode}")
            connection.inputStream.bufferedReader().use { it.readText().take(2 * 1024 * 1024) }
        } finally { connection.disconnect() }
    }

    private fun lyrics(json: JSONObject): String = json.optString("syncedLyrics").ifBlank { json.optString("plainLyrics") }
    private fun normalize(value: String): String = value.lowercase().filter(Char::isLetterOrDigit)
}
