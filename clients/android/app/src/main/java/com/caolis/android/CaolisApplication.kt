package com.caolis.android

import android.app.Application
import coil.ImageLoader
import coil.ImageLoaderFactory
import coil.disk.DiskCache
import coil.memory.MemoryCache
import com.caolis.android.cleanup.TemporaryCleanup
import com.caolis.core.Core
import java.io.File

class CaolisApplication : Application(), ImageLoaderFactory {
    override fun onCreate() {
        super.onCreate()
        Core.configureCache(File(cacheDir, "http").absolutePath)
        TemporaryCleanup.ensureScheduled(this)
    }

    override fun newImageLoader(): ImageLoader = ImageLoader.Builder(this)
        .memoryCache { MemoryCache.Builder(this).maxSizePercent(0.15).build() }
        .diskCache { DiskCache.Builder().directory(File(cacheDir, "images")).maxSizeBytes(96L shl 20).build() }
        .respectCacheHeaders(true)
        .build()
}
