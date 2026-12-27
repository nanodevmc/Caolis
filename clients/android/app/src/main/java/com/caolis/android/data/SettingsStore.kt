package com.caolis.android.data

import android.content.Context
import org.json.JSONArray
import org.json.JSONObject
import java.time.YearMonth

class SettingsStore(context: Context) {
    private val earlySkips = EarlySkipStore(context.applicationContext)
    fun earlySkipSignals(): EarlySkipSignals = earlySkips.signals()
    private val prefs = context.getSharedPreferences("caolis", Context.MODE_PRIVATE)

    var language: String
        get() = prefs.getString(KEY_LANGUAGE, "en") ?: "en"
        set(value) { prefs.edit().putString(KEY_LANGUAGE, if (value == "ru") "ru" else "en").apply() }

    var theme: String
        get() = prefs.getString(KEY_THEME, "dark-lime")?.takeIf { it in THEMES } ?: "dark-lime"
        set(value) { prefs.edit().putString(KEY_THEME, value.takeIf { it in THEMES } ?: "dark-lime").apply() }

    var autoplay: Boolean
        get() = prefs.getBoolean(KEY_AUTOPLAY, true)
        set(value) { prefs.edit().putBoolean(KEY_AUTOPLAY, value).apply() }

    fun audioFeatureSamples(): Int = prefs.getInt(KEY_PROFILE_SAMPLES, 0).coerceIn(0, 100)

    var folderUri: String?
        get() = prefs.getString(KEY_FOLDER_URI, null)
        set(value) { prefs.edit().putString(KEY_FOLDER_URI, value).apply() }

    var volume: Float
        get() = prefs.getFloat(KEY_VOLUME, 0.75f)
        set(value) { prefs.edit().putFloat(KEY_VOLUME, value.coerceIn(0f, 1f)).apply() }

    var audioOutputKey: String
        get() = prefs.getString(KEY_AUDIO_OUTPUT, "").orEmpty()
        set(value) { prefs.edit().putString(KEY_AUDIO_OUTPUT, value).apply() }

    var onboardingComplete: Boolean
        get() = prefs.getBoolean(KEY_ONBOARDING_COMPLETE, false)
        set(value) { prefs.edit().putBoolean(KEY_ONBOARDING_COMPLETE, value).apply() }

    var profileName: String
        get() = prefs.getString(KEY_PROFILE_NAME, "").orEmpty()
        set(value) { prefs.edit().putString(KEY_PROFILE_NAME, value.trim().limitProfileName()).apply() }

    fun artistRatings(): Map<String, Int> = runCatching {
        val json = JSONObject(prefs.getString(KEY_ARTIST_RATINGS, "{}").orEmpty())
        buildMap {
            val keys = json.keys()
            while (keys.hasNext()) {
                val name = keys.next().trim().lowercase()
                val rating = json.optInt(name)
                if (name.isNotEmpty() && (rating == 1 || rating == -1)) put(name, rating)
            }
        }
    }.getOrDefault(emptyMap())

    fun setArtistRating(name: String, rating: Int) = synchronized(PROFILE_LOCK) {
        val key = name.trim().lowercase()
        if (key.isEmpty() || key.codePointCount(0, key.length) > 100 || rating !in setOf(-1, 1)) return@synchronized
        val ratings = artistRatings().toMutableMap()
        if (ratings[key] == rating) ratings.remove(key) else {
            if (key !in ratings && ratings.size >= 256) return@synchronized
            ratings[key] = rating
        }
        prefs.edit().putString("artistRatings", JSONObject(ratings as Map<*, *>).toString()).apply()
    }

    fun preferredArtists(): Set<String> = readSet(KEY_PREFERRED_ARTISTS)
    fun preferredGenres(): Set<String> = readSet(KEY_PREFERRED_GENRES)
    fun artistPlays(): Map<String, Int> = readCounts(KEY_ARTIST_PLAYS)
    fun genrePlays(): Map<String, Int> = readCounts(KEY_GENRE_PLAYS)
    fun languagePlays(): Map<String, Int> = readCounts(KEY_LANGUAGE_PLAYS)

    fun importProfile(profile: ProfileTransfer) = synchronized(PROFILE_LOCK) {
        val editor = prefs.edit()
            .putString(KEY_PROFILE_NAME, profile.profileName)
            .putString(KEY_ARTIST_RATINGS, JSONObject(profile.artistRatings as Map<*, *>).toString())
            .putString(KEY_PREFERRED_ARTISTS, JSONArray(profile.preferredArtists).toString())
            .putString(KEY_PREFERRED_GENRES, JSONArray(profile.preferredGenres).toString())
            .putString(KEY_ARTIST_PLAYS, JSONObject(profile.artistPlays).toString())
            .putString(KEY_GENRE_PLAYS, JSONObject(profile.genrePlays).toString())
            .putString(KEY_LANGUAGE_PLAYS, JSONObject(profile.languagePlays).toString())
        val audio = AudioProfileState.fromTransfer(profile.audioFeatures)
        editor.putString(KEY_AUDIO_PROFILE, audio.features.joinToString(",") { it.toString() })
        editor.putInt(KEY_PROFILE_SAMPLES, audio.samples)
        editor.remove(KEY_LAST_ANALYZED_TRACK)
        editor.putLong(KEY_PROFILE_REVISION, prefs.getLong(KEY_PROFILE_REVISION, 0L) + 1L)
        editor.apply()
    }

    fun likedIds(): Set<String> = prefs.getStringSet(KEY_LIKED, emptySet())?.toSet() ?: emptySet()

    fun setLiked(id: String, liked: Boolean, credit: TrackCredit? = null) {
        val next = likedIds().toMutableSet()
        if (liked) next.add(id) else next.remove(id)
        val editor = prefs.edit().putStringSet(KEY_LIKED, next)
        if (liked && credit != null) editor.putString(KEY_CREDIT_PREFIX + id, encodeCredit(credit))
        if (!liked && !prefs.contains(KEY_PLAY_PREFIX + id)) editor.remove(KEY_CREDIT_PREFIX + id)
        if (liked) editor.putString(KEY_DISLIKED, encodeDislikes(dislikedTracks().filterNot { it.id == id }))
        editor.apply()
    }

    fun dislikedTracks(): List<Track> = runCatching {
        val array = JSONArray(prefs.getString(KEY_DISLIKED, "[]"))
        buildList {
            for (i in 0 until array.length()) {
                val item = array.optJSONObject(i) ?: continue
                val id = item.optString("id").takeIf(String::isNotBlank) ?: continue
                add(Track(id = id, title = "", artist = item.optString("artist"),
                    genre = item.optString("genre"), language = item.optString("language"), mediaUri = "").withCleanArtistSlashes())
            }
        }
    }.getOrDefault(emptyList())

    fun setDisliked(track: Track, disliked: Boolean) {
        val next = dislikedTracks().filterNot { it.id == track.id }.toMutableList()
        if (disliked) next.add(track)
        val editor = prefs.edit().putString(KEY_DISLIKED, encodeDislikes(next))
        if (disliked) editor.putStringSet(KEY_LIKED, likedIds() - track.id)
        editor.apply()
    }

    private fun encodeDislikes(tracks: List<Track>): String = JSONArray().apply {
        tracks.forEach { track ->
            put(JSONObject().put("id", track.id).put("artist", track.artist)
                .put("genre", track.genre).put("language", track.language))
        }
    }.toString()

    fun playCounts(): Map<String, Int> {
        return prefs.all.filterKeys { it.startsWith(KEY_PLAY_PREFIX) }
            .mapKeys { it.key.removePrefix(KEY_PLAY_PREFIX) }
            .mapValues { (it.value as? Int) ?: 0 }
    }

    fun addPlay(id: String, credit: TrackCredit) = synchronized(PROFILE_LOCK) {
        val key = KEY_PLAY_PREFIX + id
        val month = YearMonth.now()
        val monthlyKey = "$KEY_MONTH_PREFIX$month:$id"
        val edit = prefs.edit()
            .putInt(key, (prefs.getInt(key, 0).coerceIn(0, 999_999) + 1))
            .putInt(monthlyKey, prefs.getInt(monthlyKey, 0).coerceIn(0, 999_999) + 1)
            .putString(KEY_CREDIT_PREFIX + id, encodeCredit(credit))
        if (lastPrunedMonth != month) {
            val cutoff = month.minusMonths(23).toString()
            prefs.all.keys.filter { it.startsWith(KEY_MONTH_PREFIX) && it.removePrefix(KEY_MONTH_PREFIX).substringBefore(':') < cutoff }
                .forEach { edit.remove(it) }
            lastPrunedMonth = month
        }
        edit.apply()
    }

    fun monthlySummaries(): List<MonthSummary> {
        val values = prefs.all
        val months = mutableMapOf<String, MutableMap<String, Int>>()
        val credits = mutableMapOf<String, TrackCredit>()
        for ((key, value) in values) {
            if (!key.startsWith(KEY_MONTH_PREFIX)) continue
            val rest = key.removePrefix(KEY_MONTH_PREFIX)
            val month = rest.substringBefore(':')
            val id = rest.substringAfter(':', "")
            val count = value as? Int ?: continue
            if (month.length != 7 || id.isBlank() || count <= 0) continue
            months.getOrPut(month) { mutableMapOf() }[id] = count
            (values[KEY_CREDIT_PREFIX + id] as? String)?.let(::decodeCredit)?.let { credits[id] = it }
        }
        return ListeningHistory.summarizeMonths(months, credits)
    }

    private fun encodeCredit(credit: TrackCredit): String =
        JSONObject().put("artist", credit.artist).put("genre", credit.genre).put("language", credit.language).toString()

    private fun decodeCredit(raw: String): TrackCredit? = runCatching {
        val json = JSONObject(raw)
        TrackCredit(json.optString("artist"), json.optString("genre"), json.optString("language"))
    }.getOrNull()

    fun likedCredits(): List<TrackCredit> = likedIds().mapNotNull { id ->
        prefs.getString(KEY_CREDIT_PREFIX + id, null)?.let(::decodeCredit)
    }

    fun listeningCounts(localTracks: List<Track>): ListeningCounts {
        val values = prefs.all
        val fallback = localTracks.associateBy(Track::id)
        val plays = mutableMapOf<String, Int>()
        val credits = mutableMapOf<String, TrackCredit>()
        for ((key, value) in values) {
            if (!key.startsWith(KEY_PLAY_PREFIX)) continue
            val count = value as? Int ?: continue
            if (count <= 0) continue
            val id = key.removePrefix(KEY_PLAY_PREFIX)
            val stored = (values[KEY_CREDIT_PREFIX + id] as? String)?.let(::decodeCredit)
            val local = fallback[id]
            val credit = stored ?: local?.let { TrackCredit(it.artist, it.genre, it.language) } ?: continue
            plays[id] = count
            credits[id] = credit
        }
        return ListeningHistory.summarize(plays, credits)
    }

    private fun readSet(key: String): Set<String> = runCatching {
        val array = JSONArray(prefs.getString(key, "[]").orEmpty())
        buildSet { for (index in 0 until array.length()) array.optString(index).takeIf(String::isNotBlank)?.let(::add) }
    }.getOrDefault(emptySet())

    private fun readCounts(key: String): Map<String, Int> = runCatching {
        val json = JSONObject(prefs.getString(key, "{}").orEmpty())
        buildMap { val keys = json.keys(); while (keys.hasNext()) { val item = keys.next(); val count = json.optInt(item).coerceIn(0, 1_000_000); if (count > 0) put(item, count) } }
    }.getOrDefault(emptyMap())

    fun audioProfile(): List<Float> {
        val values = prefs.getString(KEY_AUDIO_PROFILE, "").orEmpty().split(',').mapNotNull(String::toFloatOrNull)
        return values.takeIf { it.size == AudioFeatureAnalyzer.FEATURE_COUNT } ?: emptyList()
    }

    val lastAnalyzedTrackId: String
        get() = prefs.getString(KEY_LAST_ANALYZED_TRACK, "").orEmpty()

    fun recordAudioFeatures(trackId: String, features: List<Float>) = synchronized(PROFILE_LOCK) {
        if (trackId.isBlank() || features.size != AudioFeatureAnalyzer.FEATURE_COUNT) return@synchronized
        val next = AudioProfileState(audioProfile(), audioFeatureSamples()).record(features)
        prefs.edit()
            .putString(KEY_AUDIO_PROFILE, next.features.joinToString(",") { it.toString() })
            .putInt(KEY_PROFILE_SAMPLES, next.samples)
            .putString(KEY_LAST_ANALYZED_TRACK, trackId)
            .putLong(KEY_PROFILE_REVISION, prefs.getLong(KEY_PROFILE_REVISION, 0L) + 1L)
            .apply()
    }

    companion object {
        private const val KEY_LANGUAGE = "language"
        private const val KEY_THEME = "theme"
        private const val KEY_AUTOPLAY = "autoplay"
        private const val KEY_FOLDER_URI = "folderUri"
        private const val KEY_VOLUME = "volume"
        private const val KEY_AUDIO_OUTPUT = "audioOutputKey"
        private const val KEY_ONBOARDING_COMPLETE = "onboardingComplete"
        private const val KEY_PROFILE_NAME = "profileName"
        private const val KEY_PREFERRED_ARTISTS = "preferredArtists"
        private const val KEY_PREFERRED_GENRES = "preferredGenres"
        private const val KEY_ARTIST_PLAYS = "profileArtistPlays"
        private const val KEY_GENRE_PLAYS = "profileGenrePlays"
        private const val KEY_LANGUAGE_PLAYS = "profileLanguagePlays"
        const val KEY_ARTIST_RATINGS = "artistRatings"
        const val KEY_LIKED = "likedIds"
        const val KEY_DISLIKED = "dislikedTracks"
        private const val KEY_PLAY_PREFIX = "plays:"
        private const val KEY_MONTH_PREFIX = "month:"
        private var lastPrunedMonth: YearMonth? = null
        private const val KEY_CREDIT_PREFIX = "credit:"
        fun isPlayKey(key: String?): Boolean = key?.startsWith(KEY_PLAY_PREFIX) == true
        private const val KEY_AUDIO_PROFILE = "audioFeatureProfile"
        private const val KEY_LAST_ANALYZED_TRACK = "lastAnalyzedTrack"
        private const val KEY_PROFILE_REVISION = "audioProfileRevision"
        private val PROFILE_LOCK = Any()
        fun isProfileRevisionKey(key: String?): Boolean = key == KEY_PROFILE_REVISION
        private const val KEY_PROFILE_SAMPLES = "audioFeatureSamples"
        private val THEMES = setOf("dark-lime", "dark-ocean", "dark-violet", "dark-amber")
    }
}
