package com.caolis.android.data

import java.text.Normalizer
import java.util.Locale

object TrackSearch {
    private val combiningMarks = Regex("""\p{M}+""")
    private val separators = Regex("""[^\p{L}\p{N}]+""")
    fun normalize(value: String): String = Normalizer.normalize(value.lowercase(Locale.ROOT).replace('ё', 'е'), Normalizer.Form.NFKD)
        .replace(combiningMarks, "").replace(separators, " ").trim()

    fun matches(track: Track, query: String): Boolean {
        val parsed = SearchQuery.parse(query)
        val terms = normalize(parsed.text).split(' ').filter(String::isNotBlank)
        return parsed.matchesFields(track) && matchesTerms(track, terms)
    }

    fun filter(tracks: List<Track>, query: String): List<Track> {
        val parsed = SearchQuery.parse(query)
        if (!parsed.valid) return emptyList()
        val terms = normalize(parsed.text).split(' ').filter(String::isNotBlank)
        return if (terms.isEmpty() && !parsed.filtered) tracks
        else tracks.filter { parsed.matchesFields(it) && matchesTerms(it, terms) }
    }

    private fun matchesTerms(track: Track, terms: List<String>): Boolean {
        if (terms.isEmpty()) return true
        val fields = normalize("${track.title} ${track.artist} ${track.album}")
        return terms.all { fields.contains(it) }
    }

    fun byArtist(track: Track, artist: String): Boolean {
        val name = normalize(artist)
        return name.isNotEmpty() && track.artistNames.any { normalize(it) == name }
    }

    fun merge(local: List<Track>, remote: List<Track>, query: String): List<Track> {
        if (remote.isEmpty() && query.isBlank()) return local.filter { it.isFullLength }
        val seen = mutableSetOf<String>()
        val parsed = SearchQuery.parse(query)
        val q = normalize(parsed.text)
        val terms = q.split(' ').filter(String::isNotBlank)
        return (local + remote.filter { it.mediaUri.isNotBlank() })
            .filter { it.isFullLength && parsed.matchesFields(it) && matchesTerms(it, terms) }.sortedByDescending { track ->
            val title = normalize(track.title)
            val artist = normalize(track.artist)
            (if (title == q) 8 else if (title.startsWith(q) && q.isNotEmpty()) 5 else 0) +
                (if (artist == q) 4 else 0) +
                (if (track.mediaUri.startsWith("content:")) 5 else if (track.mediaUri.isNotBlank() && !track.preview) 4 else if (track.preview) 2 else 0)
        }.filter { track ->
            val artists = track.artistNames.map(::normalize).filter(String::isNotBlank).sorted().joinToString("|")
            val key = "${normalize(track.title)}|$artists"
            seen.add(if (key == "|") track.id else key)
        }
    }
}
