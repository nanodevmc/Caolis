package com.caolis.android.playback

import android.content.Context
import android.net.Uri
import androidx.media3.common.util.UnstableApi
import androidx.media3.database.StandaloneDatabaseProvider
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DataSpec
import androidx.media3.datasource.DefaultDataSource
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.datasource.ResolvingDataSource
import androidx.media3.datasource.TransferListener
import androidx.media3.datasource.cache.CacheDataSink
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.datasource.cache.LeastRecentlyUsedCacheEvictor
import androidx.media3.datasource.cache.SimpleCache
import com.caolis.core.Core
import java.io.File
import java.security.MessageDigest

/** Open audio and temporary playback buffers have separate eviction limits. */
@androidx.annotation.OptIn(UnstableApi::class)
internal object AudioCache {
    private var cache: SimpleCache? = null
    private var bufferCache: SimpleCache? = null

    @Synchronized private fun get(context: Context): SimpleCache = cache ?: SimpleCache(
        File(context.cacheDir, "open-audio"), LeastRecentlyUsedCacheEvictor(512L shl 20),
        StandaloneDatabaseProvider(context.applicationContext),
    ).also { cache = it }

    @Synchronized private fun buffers(context: Context): SimpleCache = bufferCache ?: SimpleCache(
        File(context.cacheDir, "playback-buffer"), LeastRecentlyUsedCacheEvictor(128L shl 20),
        StandaloneDatabaseProvider(context.applicationContext),
    ).also { bufferCache = it }

    fun key(uri: String): String = "caolis-open:" + MessageDigest.getInstance("SHA-256")
        .digest(uri.toByteArray()).joinToString("") { "%02x".format(it) }

    fun bufferKey(uri: String): String = "caolis-buffer:" + key(uri).substringAfter(':')

    fun isRemote(uri: String): Boolean = Uri.parse(uri).scheme?.lowercase() in setOf("http", "https", "zaycev")

    fun keyFor(uri: String, source: String, preview: Boolean): String? = when {
        preview || !isRemote(uri) -> null
        source == "Internet Archive" || source.startsWith("Wikimedia Commons") -> key(uri)
        else -> bufferKey(uri)
    }

    private fun upstream(context: Context): DataSource.Factory {
        val http = DefaultHttpDataSource.Factory().setUserAgent(Core.browserUserAgent())
        val direct = DefaultDataSource.Factory(context.applicationContext, http)
        // Resolve only on a cache miss, so a buffered Zaycev track can start immediately.
        return ResolvingDataSource.Factory(direct) { spec ->
            if (spec.uri.scheme == "zaycev") spec.buildUpon().setUri(ZaycevStream.resolve(spec.uri))
                .setHttpRequestHeaders(spec.httpRequestHeaders + ("Referer" to "https://zaycev.net/")).build()
            else spec
        }
    }

    fun cacheFactory(context: Context, key: String): CacheDataSource.Factory {
        val selected = if (key.startsWith("caolis-open:")) get(context.applicationContext) else buffers(context.applicationContext)
        return CacheDataSource.Factory().setCache(selected).setUpstreamDataSourceFactory(upstream(context))
            .setCacheWriteDataSinkFactory(CacheDataSink.Factory().setCache(selected).setFragmentSize(256L shl 10))
            .setFlags(CacheDataSource.FLAG_IGNORE_CACHE_ON_ERROR)
    }

    fun factory(context: Context): DataSource.Factory {
        val direct = upstream(context)
        return DataSource.Factory { SelectiveSource(context.applicationContext, direct) }
    }

    private class SelectiveSource(private val context: Context, private val direct: DataSource.Factory) : DataSource {
        private var delegate: DataSource? = null
        private val listeners = mutableListOf<TransferListener>()
        override fun addTransferListener(transferListener: TransferListener) {
            listeners += transferListener
            delegate?.addTransferListener(transferListener)
        }
        override fun open(dataSpec: DataSpec): Long {
            val key = dataSpec.key.orEmpty()
            val source = if (key.startsWith("caolis-open:") || key.startsWith("caolis-buffer:")) {
                cacheFactory(context, key).createDataSource()
            } else direct.createDataSource()
            delegate = source
            listeners.forEach(source::addTransferListener)
            return source.open(dataSpec.buildUpon().setFlags(dataSpec.flags or DataSpec.FLAG_ALLOW_CACHE_FRAGMENTATION).build())
        }
        override fun read(buffer: ByteArray, offset: Int, length: Int): Int = delegate!!.read(buffer, offset, length)
        override fun getUri(): Uri? = delegate?.uri
        override fun getResponseHeaders(): Map<String, List<String>> = delegate?.responseHeaders ?: emptyMap()
        override fun close() { try { delegate?.close() } finally { delegate = null } }
    }
}
