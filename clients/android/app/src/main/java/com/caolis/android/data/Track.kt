package com.caolis.android.data

import android.net.Uri
import com.caolis.core.Core

data class Track(
    val id: String,
    val title: String,
    val artist: String,
    val artists: List<String> = emptyList(),
    val album: String = "",
    val genre: String = "",
    val language: String = "",
    val durationSeconds: Int = 0,
    val source: String = "Local library",
    val mediaUri: String,
    val preview: Boolean = false,
    val artworkUri: Uri? = null,
    val pageUri: Uri? = null,
    val licenseUri: Uri? = null,
    val liked: Boolean = false,
    val playCount: Int = 0,
    val skipCount: Int = 0,
    val audioFeatures: List<Float> = emptyList(),
) {
    val displayTitle: String by lazy { Core.trackSearchTitle(title) }

    val isFullLength: Boolean
        get() = !preview && durationSeconds !in 1..34

    val artistNames: List<String>
        get() = artists.ifEmpty { splitArtists(artist) }
}

private val artistSeparator = Regex("""\s+(?:feat\.?|ft\.?|featuring|×|x|&|and)\s+|[;,]""", RegexOption.IGNORE_CASE)

internal fun splitArtists(value: String): List<String> =
    value.split(artistSeparator).flatMap { credit ->
        val parts = credit.split('/', '\\').map(String::trim)
        if (parts.size > 1 && parts.all { part -> part.count(Char::isLetterOrDigit) >= 3 }) parts else listOf(credit)
    }.map(String::trim).filter(String::isNotBlank).distinct()

internal fun cleanArtistSlashes(value: String): String {
    val points = value.codePoints().toArray()
    return buildString {
        for (i in points.indices) {
            val point = points[i]
            if (point == '/'.code || point == '\\'.code) {
                if (i > 0 && i + 1 < points.size && Character.isLetterOrDigit(points[i - 1]) && Character.isLetterOrDigit(points[i + 1])) append(' ')
            } else appendCodePoint(point)
        }
    }
}

internal fun Track.withCleanArtistSlashes(): Track {
    if (artist.none { it == '/' || it == '\\' } && artists.isEmpty()) return this
    val names = artistNames
    return copy(
        artist = cleanArtistSlashes(artist),
        artists = if (artists.isNotEmpty() || names.size > 1) names.map(::cleanArtistSlashes) else emptyList(),
    )
}
