package com.caolis.android.playback

import android.content.Context
import android.net.Uri
import androidx.media3.common.util.UnstableApi
import androidx.media3.database.StandaloneDatabaseProvider
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DataSpec
import androidx.media3.datasource.DefaultDataSource
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.datasource.TransferListener
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.datasource.cache.LeastRecentlyUsedCacheEvictor
import androidx.media3.datasource.cache.SimpleCache
import com.caolis.core.Core
import java.io.File
import java.security.MessageDigest

/** Only explicitly open audio is cached. Catalog previews and local files bypass this cache. */
@androidx.annotation.OptIn(UnstableApi::class)
internal object AudioCache {
    private var cache: SimpleCache? = null

    @Synchronized private fun get(context: Context): SimpleCache = cache ?: SimpleCache(
        File(context.cacheDir, "open-audio"), LeastRecentlyUsedCacheEvictor(512L shl 20),
        StandaloneDatabaseProvider(context.applicationContext),
    ).also { cache = it }

    fun key(uri: String): String = "caolis-open:" + MessageDigest.getInstance("SHA-256")
        .digest(uri.toByteArray()).joinToString("") { "%02x".format(it) }

    fun factory(context: Context): DataSource.Factory {
        val http = DefaultHttpDataSource.Factory().setUserAgent(Core.browserUserAgent())
        val upstream = DefaultDataSource.Factory(context.applicationContext, http)
        val cached = CacheDataSource.Factory().setCache(get(context.applicationContext))
            .setUpstreamDataSourceFactory(upstream).setFlags(CacheDataSource.FLAG_IGNORE_CACHE_ON_ERROR)
        return DataSource.Factory { SelectiveSource(upstream, cached) }
    }

    private class SelectiveSource(private val direct: DataSource.Factory, private val cached: DataSource.Factory) : DataSource {
        private var delegate: DataSource? = null
        private val listeners = mutableListOf<TransferListener>()
        override fun addTransferListener(transferListener: TransferListener) {
            listeners += transferListener
            delegate?.addTransferListener(transferListener)
        }
        override fun open(dataSpec: DataSpec): Long {
            val resolved = if (dataSpec.uri.scheme == "zaycev")
                dataSpec.buildUpon().setUri(ZaycevStream.resolve(dataSpec.uri))
                    .setHttpRequestHeaders(dataSpec.httpRequestHeaders + ("Referer" to "https://zaycev.net/")).build() else dataSpec
            val source = if (dataSpec.key?.startsWith("caolis-open:") == true) cached.createDataSource() else direct.createDataSource()
            delegate = source
            listeners.forEach(source::addTransferListener)
            return source.open(resolved)
        }
        override fun read(buffer: ByteArray, offset: Int, length: Int): Int = delegate!!.read(buffer, offset, length)
        override fun getUri(): Uri? = delegate?.uri
        override fun getResponseHeaders(): Map<String, List<String>> = delegate?.responseHeaders ?: emptyMap()
        override fun close() { try { delegate?.close() } finally { delegate = null } }
    }
}
