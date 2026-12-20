package com.caolis.android.data

import android.net.Uri
import com.caolis.core.Core
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.channelFlow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.ConcurrentHashMap
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

data class SearchPart(val source: String, val tracks: List<Track>, val failed: Boolean = false, val elapsedMs: Long = 0)
data class ArtistInfo(val name: String, val summary: String, val pageUrl: String, val artworkUrl: String, val source: String = "Wikipedia")

class OpenAudioRepository {
    private data class Cached(val time: Long, val tracks: List<Track>)
    private val cache = ConcurrentHashMap<String, Cached>()

    suspend fun discover(artists: List<String>, likedIds: Set<String>): List<Track> {
        val request = Core.startArtistDiscovery(JSONArray(artists).toString())
        return try {
            parseTracks(awaitSearch(request)).map { it.copy(liked = it.id in likedIds) }
        } finally {
            Core.cancelCatalogSearch(request)
        }
    }

    fun search(text: String, likedIds: Set<String>, artist: Boolean = false): Flow<SearchPart> = channelFlow {
        val parsed = if (artist) SearchQuery(text = text.trim()) else SearchQuery.parse(text.trim())
        if (!parsed.valid) return@channelFlow
        val query = parsed.remoteText.trim().take(120)
        if (query.length < 2) return@channelFlow
        SOURCES.forEach { source ->
            launch(Dispatchers.IO) {
                val started = android.os.SystemClock.elapsedRealtime()
                val key = "$source:$query"
                try {
                    if (source == "zaycev") {
                        val zaycevQuery = parsed.author ?: query
                        val zaycevKey = "$source:$zaycevQuery"
                        val cached = cache[zaycevKey]?.takeIf { System.currentTimeMillis() - it.time < 300_000L }
                        if (cached != null) {
                            send(SearchPart(source, cached.tracks.map { it.copy(liked = it.id in likedIds) }, elapsedMs = android.os.SystemClock.elapsedRealtime() - started))
                            return@launch
                        }
                        val tracks = linkedMapOf<String, Track>()
                        artistPages(zaycevQuery).collect { page ->
                            page.forEach { tracks[it.id] = it.copy(liked = it.id in likedIds) }
                            send(SearchPart(source, tracks.values.toList(), elapsedMs = android.os.SystemClock.elapsedRealtime() - started))
                        }
                        if (cache.size >= 128) cache.clear()
                        cache[zaycevKey] = Cached(System.currentTimeMillis(), tracks.values.map { it.copy(liked = false) })
                        if (tracks.isEmpty()) send(SearchPart(source, emptyList(), elapsedMs = android.os.SystemClock.elapsedRealtime() - started))
                        return@launch
                    }
                    val cached = cache[key]?.takeIf { System.currentTimeMillis() - it.time < 300_000L }
                    val tracks = cached?.tracks ?: parseTracks(searchSource(query, source)).also {
                        if (cache.size >= 128) cache.clear()
                        cache[key] = Cached(System.currentTimeMillis(), it)
                    }
                    send(SearchPart(source, tracks.map { it.copy(liked = it.id in likedIds) }, elapsedMs = android.os.SystemClock.elapsedRealtime() - started))
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (_: Exception) {
                    send(SearchPart(source, emptyList(), failed = true, elapsedMs = android.os.SystemClock.elapsedRealtime() - started))
                }
            }
        }
    }

    // Artist pages arrive independently, including when a later page fails.
    private fun artistPages(name: String): Flow<List<Track>> = flow {
        val request = Core.startCatalogArtistSearch(name)
        var receivedPage = false
        try {
            while (true) {
                val page = JSONObject(awaitArtistPage(request))
                if (page.optBoolean("done")) {
                    if (!receivedPage && page.has("error")) error(page.optString("error"))
                    break
                }
                val tracks = parseTracks(page.optJSONArray("tracks")?.toString() ?: "[]")
                if (tracks.isNotEmpty()) {
                    receivedPage = true
                    emit(tracks)
                }
            }
        } finally {
            Core.cancelCatalogArtistSearch(request)
        }
    }

    private suspend fun awaitArtistPage(request: Long): String = suspendCancellableCoroutine { continuation ->
        continuation.invokeOnCancellation { Core.cancelCatalogArtistSearch(request) }
        Dispatchers.IO.dispatch(continuation.context, Runnable {
            try {
                val result = Core.awaitCatalogArtistPageJSON(request)
                if (continuation.isActive) continuation.resume(result)
            } catch (error: Exception) {
                if (continuation.isActive) continuation.resumeWithException(error)
            }
        })
    }

    // The Go request owns its HTTP context, so cancellation also stops the network work.
    private suspend fun searchSource(query: String, source: String): String =
        awaitSearch(Core.startCatalogSearch(query, source))

    private suspend fun awaitSearch(request: Long): String = suspendCancellableCoroutine { continuation ->
        continuation.invokeOnCancellation { Core.cancelCatalogSearch(request) }
        Dispatchers.IO.dispatch(continuation.context, Runnable {
            try {
                val result = Core.awaitCatalogSearchJSON(request)
                if (continuation.isActive) continuation.resume(result)
            } catch (error: Exception) {
                Core.cancelCatalogSearch(request)
                if (continuation.isActive) continuation.resumeWithException(error)
            }
        })
    }

    suspend fun artistInfo(name: String, language: String): ArtistInfo? = withContext(Dispatchers.IO) {
        val response = Core.artistInfoJSON(name, language)
        if (response == "null") return@withContext null
        val json = JSONObject(response)
        if (json.has("error")) error(json.optString("error"))
        ArtistInfo(json.optString("name"), json.optString("summary"), json.optString("pageUrl"), json.optString("artworkUrl"), json.optString("source", "Wikipedia"))
    }

    internal fun parseTracks(response: String): List<Track> {
        if (response.startsWith("{")) {
            val envelope = JSONObject(response)
            if (envelope.has("error")) error(envelope.optString("error", "Online search failed"))
        }
        val tracks = JSONArray(response)
        return buildList {
            for (index in 0 until tracks.length()) {
                val item = tracks.optJSONObject(index) ?: continue
                val stream = item.optString("streamUrl")
                val page = item.optString("pageUrl")
                if (stream.isBlank() && !page.startsWith("https://")) continue
                val names = item.optJSONArray("artists")?.let { values ->
                    List(values.length()) { values.optString(it) }.filter(String::isNotBlank)
                }.orEmpty()
                add(Track(
                    id = item.optString("id"), title = item.optString("title"),
                    artist = item.optString("artist"), artists = names,
                    album = item.optString("album"), genre = item.optString("genre"),
                    language = item.optString("language"), durationSeconds = item.optInt("durationSeconds"),
                    source = item.optString("source"), mediaUri = stream,
                    preview = item.optBoolean("preview"),
                    artworkUri = item.optString("artworkUrl").takeIf(String::isNotBlank)?.let(Uri::parse),
                    pageUri = page.takeIf(String::isNotBlank)?.let(Uri::parse),
                    licenseUri = item.optString("licenseUrl").takeIf(String::isNotBlank)?.let(Uri::parse),
                ).withCleanArtistSlashes())
            }
        }
    }

    companion object {
        val SOURCES = listOf("zaycev", "audius", "archive", "commons")
    }
}
