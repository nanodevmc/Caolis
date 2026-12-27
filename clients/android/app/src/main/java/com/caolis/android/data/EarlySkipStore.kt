package com.caolis.android.data

import android.content.Context
import org.json.JSONArray
import org.json.JSONObject
import kotlin.math.max
import kotlin.math.min

data class EarlySkipSignals(
    val tracks: Map<String, Double> = emptyMap(),
    val genres: Map<String, Double> = emptyMap(),
    val artists: Map<String, Double> = emptyMap(),
)

/** Counts active playback time and records at most one skip per track session. */
internal class EarlySkipSession {
    private var id = ""
    private var elapsed = 0L
    private var since = 0L
    private var playing = false
    private var marked = false

    fun start(trackId: String, isPlaying: Boolean, now: Long) {
        id = trackId
        elapsed = 0
        since = now
        playing = isPlaying
        marked = false
    }

    fun setPlaying(value: Boolean, now: Long) {
        if (playing == value) return
        if (playing) elapsed += max(0, now - since)
        playing = value
        since = now
    }

    fun takeSkip(trackId: String, duration: Double, now: Long): Double {
        if (trackId.isEmpty() || id != trackId || !playing || marked) return 0.0
        val seconds = (elapsed + max(0, now - since)) / 1000.0
        val weight = earlySkipWeight(seconds, duration)
        if (weight > 0) marked = true
        return weight
    }
}

internal fun earlySkipWeight(seconds: Double, duration: Double): Double {
    if (!seconds.isFinite() || seconds < 0 || (duration > 0 && seconds >= duration * 0.8)) return 0.0
    return min(1.0, max(0.0, (15.0 - seconds) / 10.0))
}

internal class EarlySkipStore(context: Context) {
    private val prefs = context.getSharedPreferences("caolis-early-skips", Context.MODE_PRIVATE)

    fun record(track: Track, weight: Double) = synchronized(lock) {
        if (track.id.isBlank() || !weight.isFinite() || weight <= 0 || weight > 1) return@synchronized
        val old = runCatching { JSONObject(prefs.getString(track.id, "{}").orEmpty()).optDouble("weight", 0.0) }.getOrDefault(0.0)
        val entry = JSONObject().put("weight", min(4.0, old + weight))
            .put("genre", track.genre.trim().lowercase()).put("artists", JSONArray(track.artistNames))
        prefs.edit().putString(track.id, entry.toString()).apply()
    }

    fun signals(): EarlySkipSignals {
        val tracks = mutableMapOf<String, Double>()
        val genres = mutableMapOf<String, Double>()
        val artists = mutableMapOf<String, Double>()
        fun add(map: MutableMap<String, Double>, name: String, weight: Double) {
            val key = name.trim().lowercase()
            if (key.isNotEmpty()) map[key] = (map[key] ?: 0.0) + weight
        }
        for ((id, raw) in prefs.all) {
            val entry = runCatching { JSONObject(raw as? String ?: return@runCatching null) }.getOrNull() ?: continue
            val weight = entry.optDouble("weight", 0.0)
            if (!weight.isFinite() || weight <= 0 || weight > 4) continue
            tracks[id] = weight
            add(genres, entry.optString("genre"), weight)
            val credits = entry.optJSONArray("artists") ?: continue
            for (i in 0 until credits.length()) add(artists, credits.optString(i), weight)
        }
        return EarlySkipSignals(tracks, genres, artists)
    }

    companion object { private val lock = Any() }
}
