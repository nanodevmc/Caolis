package com.caolis.android.playback

import android.content.Context
import android.os.Process
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DataSpec
import androidx.media3.datasource.cache.CacheWriter
import java.io.IOException
import java.util.concurrent.Executors
import java.util.concurrent.Future
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference

internal const val PREFETCH_TRACK_COUNT = 3

// Follow the player's order, including shuffle and repeat, without revisiting the current item.
internal fun upcomingIndices(current: Int, count: Int, limit: Int, next: (Int) -> Int): List<Int> {
    if (current !in 0 until count || limit <= 0) return emptyList()
    val seen = mutableSetOf(current)
    val result = mutableListOf<Int>()
    var index = current
    while (result.size < limit) {
        index = next(index)
        if (index !in 0 until count || !seen.add(index)) break
        result += index
    }
    return result
}

/** Owned by the playback service and updated on the player's application thread. */
@androidx.annotation.OptIn(UnstableApi::class)
internal class AudioPrefetch(context: Context) {
    private val context = context.applicationContext
    private val executor = Executors.newFixedThreadPool(PREFETCH_TRACK_COUNT) { task ->
        Thread({
            runCatching { Process.setThreadPriority(Process.THREAD_PRIORITY_BACKGROUND) }
            task.run()
        }, "Caolis-audio-prefetch")
    }
    private val jobs = mutableMapOf<String, Job>()

    private class Job {
        val cancelled = AtomicBoolean(false)
        val writer = AtomicReference<CacheWriter?>()
        lateinit var future: Future<*>

        fun cancel() {
            cancelled.set(true)
            writer.get()?.cancel()
            future.cancel(true)
        }
    }

    fun update(player: Player) {
        if (!player.playWhenReady || player.playbackState == Player.STATE_IDLE ||
            player.playbackState == Player.STATE_ENDED || player.repeatMode == Player.REPEAT_MODE_ONE) {
            clear()
            return
        }
        val timeline = player.currentTimeline
        val indices = upcomingIndices(player.currentMediaItemIndex, player.mediaItemCount, PREFETCH_TRACK_COUNT) { index ->
            if (timeline.isEmpty) -1 else timeline.getNextWindowIndex(index, player.repeatMode, player.shuffleModeEnabled)
        }
        val wanted = indices.mapNotNull { index ->
            val item = player.getMediaItemAt(index).localConfiguration ?: return@mapNotNull null
            val key = item.customCacheKey ?: return@mapNotNull null
            if (!AudioCache.isRemote(item.uri.toString()) ||
                !(key.startsWith("caolis-open:") || key.startsWith("caolis-buffer:"))) return@mapNotNull null
            key to item.uri
        }.toMap()
        for (key in jobs.keys.toList()) {
            if (key !in wanted) jobs.remove(key)?.cancel()
        }
        // Give the current item the available bandwidth until it starts playing.
        if (!player.isPlaying) return
        for ((key, uri) in wanted) {
            if (key in jobs) continue
            val job = Job()
            jobs[key] = job
            job.future = executor.submit {
                if (job.cancelled.get()) return@submit
                try {
                    val spec = DataSpec.Builder().setUri(uri).setKey(key)
                        .setFlags(DataSpec.FLAG_ALLOW_CACHE_FRAGMENTATION).build()
                    val source = AudioCache.cacheFactory(context, key).createDataSource()
                    val writer = CacheWriter(source, spec, null, null)
                    job.writer.set(writer)
                    if (job.cancelled.get()) writer.cancel() else writer.cache()
                } catch (_: IOException) {
                    // Playback can retry directly if prefetch fails.
                } catch (_: RuntimeException) {
                    // A provider or cache failure must never interrupt playback.
                } finally {
                    job.writer.set(null)
                }
            }
        }
    }

    private fun clear() {
        jobs.values.forEach(Job::cancel)
        jobs.clear()
    }

    fun close() {
        clear()
        executor.shutdownNow()
    }
}
