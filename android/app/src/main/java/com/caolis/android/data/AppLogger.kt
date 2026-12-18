package com.caolis.android.data

import android.content.Context
import android.util.Log
import java.io.File
import java.time.Instant

object AppLogger {
    private const val TAG = "Caolis"
    private const val MAX_BYTES = 2L * 1024 * 1024
    private val lock = Any()

    fun write(context: Context, level: String, message: String, error: Throwable? = null) {
        when (level.uppercase()) {
            "ERROR" -> Log.e(TAG, message, error)
            "WARN" -> Log.w(TAG, message, error)
            "DEBUG" -> Log.d(TAG, message, error)
            else -> Log.i(TAG, message, error)
        }
        runCatching {
            synchronized(lock) {
                val dir = File(context.filesDir, "logs").apply { mkdirs() }
                val file = File(dir, "caolis.log")
                if (file.length() >= MAX_BYTES) {
                    val old = File(dir, "caolis.log.1")
                    old.delete()
                    file.renameTo(old)
                }
                file.appendText("${Instant.now()} [${level.uppercase()}] $message${error?.let { " · ${it.javaClass.simpleName}: ${it.message}" }.orEmpty()}\n", Charsets.UTF_8)
            }
        }.onFailure { Log.e(TAG, "Could not append diagnostic log", it) }
    }
}
