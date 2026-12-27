package com.caolis.android.playback

import android.content.Context
import android.net.Uri
import android.os.Bundle
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import com.caolis.android.data.SettingsStore
import org.json.JSONArray
import org.json.JSONObject

/** Keeps the MediaSession queue and position across process restarts. */
@UnstableApi
internal class PlaybackSessionStore(context: Context) {
    private val prefs = context.getSharedPreferences("caolis-playback", Context.MODE_PRIVATE)
    private val settings = SettingsStore(context.applicationContext)

    fun saveWaveArtists(artists: List<String>) {
        prefs.edit().putString("waveArtists", JSONArray(artists).toString()).apply()
    }

    fun loadWaveArtists(): List<String> = runCatching {
        val values = JSONArray(prefs.getString("waveArtists", "[]"))
        (0 until values.length()).map { values.optString(it) }.filter(String::isNotBlank)
    }.getOrDefault(emptyList())

    fun save(player: Player, includeQueue: Boolean) {
        val editor = prefs.edit()
        if (includeQueue) {
            val queue = JSONArray()
            for (index in 0 until player.mediaItemCount) {
                val item = player.getMediaItemAt(index)
                val uri = item.localConfiguration?.uri ?: continue
                val meta = item.mediaMetadata
                val extras = meta.extras
                queue.put(JSONObject()
                    .put("id", item.mediaId).put("uri", uri.toString())
                    .put("title", meta.title?.toString().orEmpty())
                    .put("artist", meta.artist?.toString().orEmpty())
                    .put("album", meta.albumTitle?.toString().orEmpty())
                    .put("artwork", meta.artworkUri?.toString().orEmpty())
                    .put("source", extras?.getString("source").orEmpty())
                    .put("genre", extras?.getString("genre").orEmpty())
                    .put("language", extras?.getString("language").orEmpty())
                    .put("duration", extras?.getInt("durationSeconds") ?: 0)
                    .put("preview", extras?.getBoolean("preview") ?: false)
                    .put("wave", extras?.getBoolean("wave") ?: false)
                    .put("page", extras?.getString("pageUri").orEmpty())
                    .put("artists", JSONArray(extras?.getStringArrayList("artists").orEmpty())))
            }
            editor.putString("queue", queue.toString())
        }
        editor.putInt("index", player.currentMediaItemIndex)
            .putLong("position", player.currentPosition.coerceAtLeast(0L))
            .putInt("repeat", player.repeatMode)
            .putBoolean("shuffle", player.shuffleModeEnabled)
            .apply()
    }

    fun restore(player: Player): Boolean = runCatching {
        val queue = JSONArray(prefs.getString("queue", "[]"))
        val disliked = settings.dislikedTracks().mapTo(mutableSetOf()) { it.id }
        val originalIndices = mutableListOf<Int>()
        val items = buildList {
            for (index in 0 until queue.length()) {
                val item = queue.optJSONObject(index) ?: continue
                val id = item.optString("id")
                val uri = Uri.parse(item.optString("uri"))
                if (id.isBlank() || id in disliked || uri.scheme !in setOf("content", "file", "http", "https", "zaycev")) continue
                val artists = item.optJSONArray("artists") ?: JSONArray()
                val extras = Bundle().apply {
                    putString("mediaUri", uri.toString())
                    putString("source", item.optString("source"))
                    putString("genre", item.optString("genre"))
                    putString("language", item.optString("language"))
                    putInt("durationSeconds", item.optInt("duration"))
                    putBoolean("preview", item.optBoolean("preview"))
                    putBoolean("wave", item.optBoolean("wave"))
                    putString("pageUri", item.optString("page").takeIf(String::isNotBlank))
                    putStringArrayList("artists", ArrayList((0 until artists.length()).map { artists.optString(it) }))
                }
                val metadata = MediaMetadata.Builder()
                    .setTitle(item.optString("title")).setArtist(item.optString("artist"))
                    .setAlbumTitle(item.optString("album")).setExtras(extras)
                    .setArtworkUri(item.optString("artwork").takeIf(String::isNotBlank)?.let(Uri::parse))
                    .build()
                add(MediaItem.Builder().setMediaId(id).setUri(uri)
                    .setCustomCacheKey(AudioCache.keyFor(uri.toString(), item.optString("source"), item.optBoolean("preview")))
                    .setMediaMetadata(metadata).build())
                originalIndices.add(index)
            }
        }
        if (items.isEmpty()) return@runCatching false
        val savedIndex = prefs.getInt("index", 0)
        val index = originalIndices.indexOf(savedIndex).takeIf { it >= 0 }
            ?: originalIndices.indexOfFirst { it > savedIndex }.takeIf { it >= 0 } ?: 0
        val position = if (originalIndices[index] == savedIndex) prefs.getLong("position", 0L).coerceAtLeast(0L) else 0L
        player.repeatMode = prefs.getInt("repeat", Player.REPEAT_MODE_OFF).coerceIn(Player.REPEAT_MODE_OFF, Player.REPEAT_MODE_ALL)
        player.shuffleModeEnabled = prefs.getBoolean("shuffle", false)
        player.setMediaItems(items, index, position)
        player.prepare()
        true
    }.getOrDefault(false)
}
