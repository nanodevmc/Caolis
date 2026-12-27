package com.caolis.android.data

data class TrackCredit(val artist: String = "", val genre: String = "", val language: String = "")

data class ListeningCounts(
    val artists: Map<String, Int> = emptyMap(),
    val genres: Map<String, Int> = emptyMap(),
    val languages: Map<String, Int> = emptyMap(),
)

data class MonthSummary(
    val month: String, val plays: Int, val tracks: Int,
    val artists: Map<String, Int>, val languages: Map<String, Int>,
)

object ListeningHistory {
    fun summarizeMonths(plays: Map<String, Map<String, Int>>, credits: Map<String, TrackCredit>): List<MonthSummary> =
        plays.toSortedMap(reverseOrder()).map { (month, counts) ->
            val summary = summarize(counts, credits)
            MonthSummary(month, counts.values.sum(), counts.count { it.value > 0 }, summary.artists, summary.languages)
        }

    fun summarize(plays: Map<String, Int>, credits: Map<String, TrackCredit>): ListeningCounts {
        val artists = mutableMapOf<String, Int>()
        val genres = mutableMapOf<String, Int>()
        val languages = mutableMapOf<String, Int>()
        fun add(values: MutableMap<String, Int>, name: String, count: Int) {
            val key = name.trim().lowercase()
            if (key.isNotEmpty()) values[key] = ((values[key] ?: 0).toLong() + count).coerceAtMost(1_000_000L).toInt()
        }
        for ((id, count) in plays) {
            if (count <= 0) continue
            val credit = credits[id] ?: continue
            for (artist in splitArtists(credit.artist)) add(artists, artist, count)
            add(genres, credit.genre, count)
            add(languages, credit.language, count)
        }
        return ListeningCounts(artists, genres, languages)
    }
}
