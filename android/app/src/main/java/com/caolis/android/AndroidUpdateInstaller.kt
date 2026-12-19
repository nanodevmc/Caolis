package com.caolis.android

import android.content.Context
import android.content.Intent
import android.content.pm.PackageInfo
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.core.content.FileProvider
import com.caolis.core.Core
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.io.File

internal data class AndroidReleaseAsset(val version: String, val size: Long, val sha256: String) {
    companion object {
        fun from(version: String, json: JSONObject?): AndroidReleaseAsset? {
            if (json == null || json.optString("name") != "Caolis-Android.apk" ||
                !Regex("""(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)""").matches(version)) return null
            val hash = json.optString("sha256")
            val size = json.optLong("size")
            if (!Regex("[a-f0-9]{64}").matches(hash) || size !in 1..(512L shl 20)) return null
            return AndroidReleaseAsset(version, size, hash)
        }
    }
}

internal class AndroidUpdateInstaller(private val context: Context) {
    suspend fun prepare(asset: AndroidReleaseAsset): File = withContext(Dispatchers.IO) {
        val root = File(context.cacheDir, "updates").apply { check(mkdirs() || isDirectory) }
        val directory = java.nio.file.Files.createTempDirectory(root.toPath(), "update-").toFile()
        val apk = File(directory, "Caolis-Android.apk")
        try {
            val error = Core.downloadReleaseAsset(asset.version, apk.name, asset.sha256, asset.size, apk.absolutePath)
            check(error.isEmpty()) { "Download failed: $error" }
            verifyPackage(apk, asset.version)
            apk
        } catch (error: Exception) {
            directory.deleteRecursively()
            throw error
        }
    }

    @Suppress("DEPRECATION")
    private fun verifyPackage(apk: File, version: String) {
        val manager = context.packageManager
        val flags = if (Build.VERSION.SDK_INT >= 28) PackageManager.GET_SIGNING_CERTIFICATES else PackageManager.GET_SIGNATURES
        val candidate = manager.getPackageArchiveInfo(apk.absolutePath, flags) ?: error("Invalid APK")
        val installed = manager.getPackageInfo(context.packageName, flags)
        fun signatures(info: PackageInfo): Set<String> =
            (if (Build.VERSION.SDK_INT >= 28) info.signingInfo?.apkContentsSigners else info.signatures)
                .orEmpty().mapTo(mutableSetOf()) { it.toCharsString() }
        fun code(info: PackageInfo): Long = if (Build.VERSION.SDK_INT >= 28) info.longVersionCode else info.versionCode.toLong()
        val expected = signatures(installed)
        check(candidate.packageName == context.packageName && candidate.versionName == version &&
            code(candidate) > code(installed) && expected.isNotEmpty() && signatures(candidate) == expected) {
            "APK package, version or signing certificate does not match"
        }
    }

    fun canInstall(): Boolean = context.packageManager.canRequestPackageInstalls()

    fun openPermissionSettings() {
        context.startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:${context.packageName}")))
    }

    fun install(apk: File) {
        val uri = FileProvider.getUriForFile(context, "${context.packageName}.updates", apk)
        context.startActivity(Intent(Intent.ACTION_VIEW).setDataAndType(uri, "application/vnd.android.package-archive")
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION))
    }
}
