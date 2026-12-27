package com.caolis.android.data

import android.content.Context
import android.media.MediaMetadataRetriever
import android.net.Uri
import androidx.documentfile.provider.DocumentFile
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.security.MessageDigest
import java.io.File
import java.util.ArrayDeque

class LocalAudioRepository(private val context: Context) {
    suspend fun scan(treeUri: Uri, likedIds: Set<String>, playCounts: Map<String, Int>): List<Track> =
        withContext(Dispatchers.IO) {
            val root = DocumentFile.fromTreeUri(context, treeUri) ?: return@withContext emptyList()
            val savedFeatures = TrackFeatureStore(context).getAll()
            val pending = ArrayDeque<DocumentFile>()
            val tracks = ArrayList<Track>()
            pending.add(root)
            while (pending.isNotEmpty() && tracks.size < MAX_TRACKS) {
                val folder = pending.removeFirst()
                val children = runCatching { folder.listFiles() }.getOrElse { emptyArray() }
                for (file in children) {
                    if (file.isDirectory) {
                        if (pending.size < MAX_PENDING_FOLDERS) pending.addLast(file)
                        continue
                    }
                    if (!isAudio(file)) continue
                    val uri = file.uri
                    val id = sha256(uri.toString()).take(24)
                    val metadata = readMetadata(uri, file.name.orEmpty(), id)
                    if (metadata.duration in 1..34) continue
                    tracks += Track(
                        id = id,
                        title = metadata.title,
                        artist = metadata.artist,
                        album = metadata.album,
                        genre = metadata.genre,
                        language = "",
                        durationSeconds = metadata.duration,
                        source = "Local library",
                        mediaUri = uri.toString(),
                        artworkUri = metadata.artwork,
                        liked = id in likedIds,
                        playCount = playCounts[id] ?: 0,
                        audioFeatures = savedFeatures[id].orEmpty(),
                    ).withCleanArtistSlashes()
                    if (tracks.size >= MAX_TRACKS) break
                }
            }
            tracks.sortedBy { it.title.lowercase() }
        }

    private fun isAudio(file: DocumentFile): Boolean {
        val mime = file.type.orEmpty().lowercase()
        if (mime.startsWith("audio/")) return true
        return AUDIO_EXTENSIONS.any { file.name.orEmpty().endsWith(it, ignoreCase = true) }
    }

    private fun readMetadata(uri: Uri, fallbackTitle: String, id: String): Metadata {
        val retriever = MediaMetadataRetriever()
        return try {
            retriever.setDataSource(context, uri)
            Metadata(
                title = retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_TITLE)?.takeIf(String::isNotBlank)
                    ?: fallbackTitle.substringBeforeLast('.', fallbackTitle),
                artist = retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_ARTIST).orEmpty(),
                album = retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_ALBUM).orEmpty(),
                genre = retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_GENRE).orEmpty(),
                duration = (retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_DURATION)?.toLongOrNull()?.div(1000L) ?: 0L).toInt(),
                artwork = cachedArtwork(retriever, id),
            )
        } catch (_: Exception) {
            Metadata(fallbackTitle.substringBeforeLast('.', fallbackTitle), "", "", "", 0)
        } finally {
            runCatching { retriever.release() }
        }
    }

    private fun sha256(value: String): String = MessageDigest.getInstance("SHA-256")
        .digest(value.toByteArray()).joinToString("") { "%02x".format(it) }

    private fun cachedArtwork(retriever: MediaMetadataRetriever, id: String): Uri? = runCatching {
        val directory = File(context.cacheDir, "artwork").apply { mkdirs() }
        val file = File(directory, "$id.jpg")
        if (!file.exists()) {
            val bytes = retriever.embeddedPicture ?: return@runCatching null
            if (bytes.size > 8 * 1024 * 1024) return@runCatching null
            file.writeBytes(bytes)
        }
        Uri.fromFile(file)
    }.getOrNull()

    private data class Metadata(val title: String, val artist: String, val album: String, val genre: String, val duration: Int, val artwork: Uri? = null)

    companion object {
        private const val MAX_TRACKS = 20_000
        private const val MAX_PENDING_FOLDERS = 10_000
        private val AUDIO_EXTENSIONS = setOf(".mp3", ".m4a", ".aac", ".flac", ".ogg", ".opus", ".wav", ".wma")
    }
}
