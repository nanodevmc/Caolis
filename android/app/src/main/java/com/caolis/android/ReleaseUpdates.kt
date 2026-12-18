package com.caolis.android

import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.net.Uri
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.lifecycle.lifecycleScope
import com.caolis.android.data.SettingsStore
import com.caolis.core.Core
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

internal class ReleaseUpdates(private val activity: ComponentActivity) {
    private val prefs = activity.getSharedPreferences("caolis", Activity.MODE_PRIVATE)
    private var timer: Job? = null
    private var checking = false
    private var showWhenReady = false
    private var latest: JSONObject? = null
    private val ru get() = SettingsStore(activity).language == "ru"

    fun showNewChangelog() {
        if (prefs.getString("seenChangelogVersion", null) != Core.currentVersion()) showChangelog()
    }

    fun showChangelog() {
        val version = Core.currentVersion()
        val notes = Core.currentChangelog(if (ru) "ru" else "en")
        if (notes.isBlank() || activity.isFinishing) return
        AlertDialog.Builder(activity)
            .setTitle(if (ru) "Что нового · $version" else "What's new · $version")
            .setMessage(notes)
            .setPositiveButton("OK", null)
            .setOnDismissListener { prefs.edit().putString("seenChangelogVersion", version).apply() }
            .show()
    }

    fun start() {
        if (timer != null) return
        timer = activity.lifecycleScope.launch {
            while (isActive) {
                check(false)
                delay(15 * 60 * 1000L)
            }
        }
    }

    fun stop() {
        timer?.cancel()
        timer = null
    }

    fun showUpdates() {
        activity.lifecycleScope.launch { check(true) }
    }

    private suspend fun check(show: Boolean) {
        if (checking) {
            showWhenReady = showWhenReady || show
            return
        }
        checking = true
        showWhenReady = show
        try {
            val response = withContext(Dispatchers.IO) { runCatching { Core.checkUpdatesJSON() }.getOrNull() }
            if (activity.isFinishing) return
            val data = response?.takeIf { it.isNotBlank() }?.let { runCatching { JSONObject(it) }.getOrNull() }
            val failed = response == null || data?.has("error") == true || !response.isNullOrBlank() && data == null
            latest = data?.takeIf { it.has("version") && it.has("url") }
            val version = latest?.optString("version")
            if (version != null && prefs.getString("notifiedRelease", null) != version) {
                prefs.edit().putString("notifiedRelease", version).apply()
                Toast.makeText(activity, if (ru) "Доступно обновление $version" else "Update $version available", Toast.LENGTH_LONG).show()
            }
            if (showWhenReady) {
                val release = latest
                val dialog = AlertDialog.Builder(activity)
                    .setTitle(if (ru) "Обновления" else "Updates")
                    .setMessage(when {
                        failed -> if (ru) "Не удалось проверить обновления." else "Could not check for updates."
                        release == null -> if (ru) "Установлена последняя версия." else "You're up to date."
                        else -> "${release.optString("version")}\n\n${release.optString("notes")}"
                    })
                    .setNegativeButton(if (ru) "Закрыть" else "Close", null)
                if (release != null) dialog.setPositiveButton(if (ru) "Открыть релиз" else "Open release") { _, _ ->
                    val url = release.optString("url")
                    if (url.startsWith("${Core.projectURL()}/releases/tag/v")) {
                        runCatching { activity.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url))) }
                    }
                }
                dialog.show()
            }
        } finally {
            checking = false
            showWhenReady = false
        }
    }
}
