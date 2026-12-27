package com.caolis.android.data

/** Explicit metadata filters can be combined with ordinary search text. */
data class SearchQuery(
    val text: String = "",
    val author: String? = null,
    val song: String? = null,
) {
    val valid: Boolean get() = (author == null || TrackSearch.normalize(author).isNotEmpty()) &&
        (song == null || TrackSearch.normalize(song).isNotEmpty())
    val filtered: Boolean get() = author != null || song != null
    val remoteText: String get() = listOfNotNull(author, song, text).filter(String::isNotBlank).joinToString(" ")

    fun matchesFields(track: Track): Boolean {
        if (!valid) return false
        if (author != null && !TrackSearch.byArtist(track, author)) return false
        return song == null || TrackSearch.normalize(track.title).contains(TrackSearch.normalize(song))
    }

    companion object {
        private val fields = Regex("""(?iu)(?:^|\s)(author|song|автор|песня):""")

        fun parse(input: String): SearchQuery {
            val matches = fields.findAll(input).toList()
            if (matches.isEmpty()) return SearchQuery(text = input.trim())
            var text = input.substring(0, matches.first().range.first).trim()
            var author: String? = null
            var song: String? = null
            matches.forEachIndexed { index, match ->
                val end = matches.getOrNull(index + 1)?.range?.first ?: input.length
                val value = input.substring(match.range.last + 1, end).trim()
                val field: String
                val rest: String
                if (value.startsWith("(")) {
                    val close = value.indexOf(')', 1)
                    field = if (close < 0) value.substring(1) else value.substring(1, close)
                    rest = if (close < 0) "" else value.substring(close + 1).trim()
                } else {
                    field = value.substringBefore(' ')
                    rest = value.substring(field.length).trim()
                }
                if (match.groupValues[1].equals("author", true) || match.groupValues[1].equals("автор", true)) {
                    author = field.trim()
                } else {
                    song = field.trim()
                }
                text = listOf(text, rest).filter(String::isNotBlank).joinToString(" ")
            }
            return SearchQuery(text, author, song)
        }
    }
}
