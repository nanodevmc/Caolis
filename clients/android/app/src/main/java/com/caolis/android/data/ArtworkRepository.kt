package com.caolis.android.data

import com.caolis.core.Core
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit
import kotlinx.coroutines.withContext
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.FutureTask

internal data class ArtworkKey(val title: String, val artist: String, val album: String)

internal class ArtworkCache(private val capacity: Int = 512, private val now: () -> Long = System::currentTimeMillis) {
    data class Entry(val url: String?, val time: Long)
    private val entries = LinkedHashMap<ArtworkKey, Entry>(64, 0.75f, true)

    @Synchronized fun get(key: ArtworkKey): Entry? = entries[key]?.takeIf {
        now() - it.time < if (it.url == null) 300_000L else 86_400_000L
    }

    @Synchronized fun put(key: ArtworkKey, url: String?) {
        entries[key] = Entry(url, now())
        if (entries.size > capacity) entries.remove(entries.keys.first())
    }
}

/** Resolves missing artwork off the UI thread, with bounded concurrent lookups. */
object ArtworkRepository {
    private val permits = Semaphore(3)
    private val inFlight = ConcurrentHashMap<ArtworkKey, FutureTask<String?>>()
    private val cache = ArtworkCache()

    suspend fun find(title: String, artist: String, album: String): String? {
        val key = ArtworkKey(title.trim(), artist.trim(), album.trim())
        if (key.title.isEmpty() || key.artist.isEmpty()) return null
        cache.get(key)?.let { return it.url }
        return withContext(Dispatchers.IO) {
            permits.withPermit {
                cache.get(key)?.let { return@withPermit it.url }
                val task = inFlight.computeIfAbsent(key) {
                    FutureTask<String?> { Core.lookupArtwork(key.title, key.artist, key.album).takeIf(String::isNotBlank) }
                }
                try {
                    task.run()
                    val url = task.get()
                    cache.put(key, url)
                    url
                } catch (_: Exception) {
                    null
                } finally {
                    inFlight.remove(key, task)
                }
            }
        }
    }
}
