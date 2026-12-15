package com.caolis.android.data

import android.net.Uri
import com.caolis.core.Core
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject

class OpenAudioRepository {
    suspend fun search(text: String, likedIds: Set<String> = emptySet()): List<Track> = withContext(Dispatchers.IO) {
        if (Core.buildArchiveQuery(text).isBlank()) return@withContext emptyList()
        val response = Core.searchArchiveJSON(text)
        if (response.startsWith("{")) {
            val envelope = JSONObject(response)
            if (envelope.has("error")) error(envelope.optString("error", "Online search failed"))
        }
        val tracks = JSONArray(response)
        buildList {
            for (index in 0 until tracks.length()) {
                val item = tracks.optJSONObject(index) ?: continue
                val stream = item.optString("streamUrl")
                if (stream.isBlank()) continue
                add(
                    Track(
                        id = item.optString("id"),
                        title = item.optString("title"),
                        artist = item.optString("artist"),
                        album = item.optString("album"),
                        genre = item.optString("genre"),
                        language = item.optString("language"),
                        durationSeconds = item.optInt("durationSeconds"),
                        source = item.optString("source", "Internet Archive"),
                        mediaUri = stream,
                        artworkUri = item.optString("artworkUrl").takeIf(String::isNotBlank)?.let(Uri::parse),
                        pageUri = item.optString("pageUrl").takeIf(String::isNotBlank)?.let(Uri::parse),
                        licenseUri = item.optString("licenseUrl").takeIf(String::isNotBlank)?.let(Uri::parse),
                        liked = item.optString("id") in likedIds,
                        playCount = item.optInt("playCount"),
                        skipCount = item.optInt("skipCount"),
                        audioFeatures = item.optJSONArray("audioFeatures")?.let { values ->
                            List(values.length()) { values.optDouble(it).toFloat() }
                        }.orEmpty(),
                    ),
                )
            }
        }
    }
}
