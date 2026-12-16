package com.caolis.android

import android.app.Application
import coil.ImageLoader
import coil.ImageLoaderFactory
import coil.disk.DiskCache
import com.caolis.core.Core
import java.io.File

class CaolisApplication : Application(), ImageLoaderFactory {
    override fun onCreate() {
        super.onCreate()
        Core.configureCache(File(cacheDir, "http").absolutePath)
    }

    override fun newImageLoader(): ImageLoader = ImageLoader.Builder(this)
        .diskCache { DiskCache.Builder().directory(File(cacheDir, "images")).maxSizeBytes(96L shl 20).build() }
        .respectCacheHeaders(true)
        .build()
}
