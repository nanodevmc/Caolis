package com.caolis.android

import android.app.Activity
import android.content.Intent
import android.net.Uri
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.lifecycleScope
import com.caolis.android.data.SettingsStore
import com.caolis.android.data.AppLogger
import com.caolis.core.Core
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.io.File

internal class ReleaseUpdates(private val activity: ComponentActivity) {
    private data class DialogContent(
        val title: String,
        val message: String,
        val releaseUrl: String? = null,
        val changelogVersion: String? = null,
        val asset: AndroidReleaseAsset? = null,
    )

    private val prefs = activity.getSharedPreferences("caolis", Activity.MODE_PRIVATE)
    private var timer: Job? = null
    private var checking = false
    private var showWhenReady = false
    private var latest: JSONObject? = null
    private var dialog by mutableStateOf<DialogContent?>(null)
    private var installing by mutableStateOf(false)
    private var installJob: Job? = null
    private var pendingApk: File? = null
    private var awaitingPermission = false
    private val installer = AndroidUpdateInstaller(activity)

    private val ru get() = SettingsStore(activity).language == "ru"

    fun showNewChangelog() {
        if (prefs.getString("seenChangelogVersion", null) != Core.currentVersion()) showChangelog()
    }

    fun showChangelog() {
        val version = Core.currentVersion()
        val notes = Core.currentChangelog(if (ru) "ru" else "en")
        if (notes.isBlank() || activity.isFinishing) return
        dialog = DialogContent(
            title = if (ru) "Что нового · $version" else "What's new · $version",
            message = notes,
            changelogVersion = version,
        )
    }

    @Composable
    fun DialogHost() {
        val content = dialog ?: return
        AlertDialog(
            onDismissRequest = ::dismissDialog,
            containerColor = SurfaceTwo,
            title = { Text(content.title) },
            text = {
                Text(
                    content.message,
                    color = Muted,
                    modifier = Modifier.heightIn(max = 400.dp).verticalScroll(rememberScrollState()),
                )
            },
            dismissButton = if (content.releaseUrl != null || content.asset != null) {
                { TextButton(onClick = ::dismissDialog) { Text(if (ru) "Закрыть" else "Close") } }
            } else null,
            confirmButton = {
                TextButton(enabled = !installing, onClick = {
                    if (content.asset != null) {
                        installUpdate(content.asset)
                    } else {
                        val url = content.releaseUrl
                        dismissDialog()
                        if (url != null && url.startsWith("${Core.projectURL()}/releases/tag/v")) {
                            runCatching { activity.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url))) }
                        }
                    }
                }) {
                    Text(when {
                        installing -> if (ru) "Загрузка…" else "Downloading…"
                        content.asset != null -> if (ru) "Установить обновление" else "Install update"
                        content.releaseUrl != null -> if (ru) "Открыть релиз" else "Open release"
                        else -> "OK"
                    })
                }
            },
        )
    }

    private fun dismissDialog() {
        installJob?.cancel()
        installJob = null
        installing = false
        dialog?.changelogVersion?.let { prefs.edit().putString("seenChangelogVersion", it).apply() }
        dialog = null
    }

    private fun installUpdate(asset: AndroidReleaseAsset) {
        if (installing) return
        installing = true
        installJob = activity.lifecycleScope.launch {
            try {
                val apk = installer.prepare(asset)
                pendingApk = apk
                if (installer.canInstall()) {
                    openInstaller()
                } else {
                    awaitingPermission = true
                    installer.openPermissionSettings()
                }
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                updateFailed(error)
            } finally {
                installing = false
            }
        }
    }

    fun onResume() {
        if (!awaitingPermission) return
        awaitingPermission = false
        if (installer.canInstall()) {
            try { openInstaller() } catch (error: Exception) { updateFailed(error) }
        } else {
            pendingApk = null
            dialog = DialogContent(
                if (ru) "Установка обновления" else "Install update",
                if (ru) "Разреши установку приложений для Caolis и повтори попытку."
                else "Allow Caolis to install apps and try again.",
            )
        }
    }

    private fun openInstaller() {
        val apk = pendingApk ?: error("No pending APK")
        installer.install(apk)
        pendingApk = null
        dialog = null
    }

    private fun updateFailed(error: Exception) {
        awaitingPermission = false
        pendingApk = null
        AppLogger.write(activity, "WARN", "Update installation failed", error)
        dialog = DialogContent(
            if (ru) "Установка обновления" else "Install update",
            if (ru) "Не удалось установить обновление. Проверь подключение и совпадение подписи приложения."
            else "Could not install the update. Check your connection and the app signing certificate.",
        )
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
                dialog = DialogContent(
                    title = if (ru) "Обновления" else "Updates",
                    message = when {
                        failed -> if (ru) "Не удалось проверить обновления." else "Could not check for updates."
                        release == null -> if (ru) "Установлена последняя версия." else "You're up to date."
                        else -> "${release.optString("version")}\n\n${release.optString("notes")}"
                    },
                    releaseUrl = release?.optString("url")?.takeIf { it.isNotBlank() },
                    asset = if (release != null) AndroidReleaseAsset.from(release.optString("version"), release.optJSONObject("androidApk")) else null,
                )
            }
        } finally {
            checking = false
            showWhenReady = false
        }
    }
}
