package com.caolis.android.data

import android.net.Uri
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import java.security.MessageDigest
import java.util.concurrent.Executors
import java.util.concurrent.Future

class OpenAudioRepository {
    suspend fun search(text: String, likedIds: Set<String> = emptySet()): List<Track> = withContext(Dispatchers.IO) {
        val query = ArchiveQuery.build(text) ?: return@withContext emptyList()
        val searchURL = Uri.parse("https://archive.org/advancedsearch.php")
            .buildUpon()
            .appendQueryParameter("q", query)
            .appendQueryParameter("fl[]", "identifier,title,creator,licenseurl,language,subject")
            .appendQueryParameter("rows", "80")
            .appendQueryParameter("page", "1")
            .appendQueryParameter("sort[]", "downloads desc")
            .appendQueryParameter("output", "json")
            .build()
        val docs = JSONObject(get(searchURL.toString())).optJSONObject("response")?.optJSONArray("docs") ?: JSONArray()
        val executor = Executors.newFixedThreadPool(8)
        try {
            val tasks = (0 until minOf(docs.length(), 50)).mapNotNull { index ->
                val item = docs.optJSONObject(index) ?: return@mapNotNull null
                val identifier = item.optString("identifier")
                if (identifier.isBlank()) return@mapNotNull null
                executor.submit<Track?> { loadTrack(identifier, item) }
            }
            tasks.mapNotNull(Future<Track?>::get).map { track -> track.copy(liked = track.id in likedIds) }
        } finally {
            executor.shutdownNow()
        }
    }

    private fun loadTrack(identifier: String, searchItem: JSONObject): Track? = runCatching {
        val encoded = URLEncoder.encode(identifier, Charsets.UTF_8.name()).replace("+", "%20")
        val response = JSONObject(get("https://archive.org/metadata/$encoded"))
        val metadata = response.optJSONObject("metadata") ?: return null
        val license = metadata.optString("licenseurl").ifBlank { searchItem.optString("licenseurl") }
        if (!isCreativeCommons(license)) return null
        val files = response.optJSONArray("files") ?: return null
        val audio = chooseMp3(files) ?: return null
        val title = metadata.optString("title").ifBlank { searchItem.optString("title").ifBlank { identifier } }
        val creator = value(metadata.opt("creator")).ifBlank { value(searchItem.opt("creator")).ifBlank { "Internet Archive" } }
        val id = sha256("$identifier/${audio.first}").take(24)
        val artwork = Uri.parse("https://archive.org/services/img/$encoded")
        Track(
            id = "ia-$id",
            title = title,
            artist = creator,
            album = metadata.optString("album").ifBlank { metadata.optString("year") },
            genre = value(metadata.opt("subject")).ifBlank { value(searchItem.opt("subject")) },
            language = metadata.optString("language").ifBlank { searchItem.optString("language") },
            durationSeconds = audio.second,
            source = "Internet Archive",
            mediaUri = "https://archive.org/download/$encoded/${Uri.encode(audio.first)}",
            artworkUri = artwork,
            pageUri = Uri.parse("https://archive.org/details/$encoded"),
            licenseUri = Uri.parse(license),
        )
    }.getOrNull()

    private fun chooseMp3(files: JSONArray): Pair<String, Int>? {
        var best: Pair<String, Int>? = null
        var bestScore = -1
        for (index in 0 until files.length()) {
            val file = files.optJSONObject(index) ?: continue
            val name = file.optString("name")
            if (!name.endsWith(".mp3", ignoreCase = true) || file.optString("private").equals("true", true)) continue
            val format = file.optString("format").lowercase()
            val score = when {
                "128kbps" in format || "vbr mp3" in format -> 3
                "64kbps" in format -> 2
                else -> 1
            }
            val seconds = file.optString("length").toDoubleOrNull()?.toInt() ?: 0
            if (score > bestScore || (score == bestScore && seconds > (best?.second ?: 0))) {
                best = name to seconds
                bestScore = score
            }
        }
        return best
    }

    private fun get(address: String): String {
        val connection = URL(address).openConnection() as HttpURLConnection
        connection.connectTimeout = 7_000
        connection.readTimeout = 7_000
        connection.setRequestProperty("User-Agent", "Caolis Android/0.1 (+https://github.com/nanodevmc/Caolis)")
        return connection.useConnection { input ->
            if (connection.responseCode !in 200..299) error("Internet Archive HTTP ${connection.responseCode}")
            input.bufferedReader().use { it.readText().take(8 * 1024 * 1024) }
        }
    }

    private fun HttpURLConnection.useConnection(block: (java.io.InputStream) -> String): String = try {
        block(inputStream)
    } finally {
        disconnect()
    }

    private fun isCreativeCommons(value: String): Boolean {
        val host = Uri.parse(value).host?.lowercase() ?: return false
        return host == "creativecommons.org" || host.endsWith(".creativecommons.org")
    }

    private fun value(raw: Any?): String = when (raw) {
        is String -> raw.trim()
        is JSONArray -> (0 until raw.length()).map { raw.optString(it) }.filter(String::isNotBlank).joinToString(", ")
        else -> ""
    }

    private fun sha256(value: String): String = MessageDigest.getInstance("SHA-256")
        .digest(value.toByteArray()).joinToString("") { "%02x".format(it) }
}
