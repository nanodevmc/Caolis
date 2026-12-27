package com.caolis.android

import kotlin.math.ceil

private val lyricTimeTag = Regex("""\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?]""")

internal fun parseTimedLyrics(raw: String): List<Pair<Long, String>> =
    raw.take(256 * 1024).lineSequence().take(4096).flatMap { line ->
        val words = lyricTimeTag.replace(line, "").trim()
        if (words.isBlank()) emptySequence() else lyricTimeTag.findAll(line).map { tag ->
            val minutes = tag.groupValues[1].toLongOrNull() ?: 0L
            val seconds = tag.groupValues[2].toLongOrNull() ?: 0L
            val fraction = tag.groupValues[3].padEnd(3, '0').take(3).toLongOrNull() ?: 0L
            (minutes * 60_000L + seconds * 1_000L + fraction) to words
        }
    }.take(4096).sortedBy { it.first }.toList()

internal fun lyricActiveIndex(lines: List<Pair<Long, String>>, position: Long): Int {
    if (position < 0) return -1
    var low = 0
    var high = lines.size
    while (low < high) {
        val mid = (low + high) ushr 1
        if (lines[mid].first <= position) low = mid + 1 else high = mid
    }
    return low - 1
}

internal fun lyricRevealCount(text: String, fraction: Float): Int =
    ceil(text.codePointCount(0, text.length) * fraction.coerceIn(0f, 1f)).toInt()

internal fun lyricTextPrefix(text: String, count: Int): Pair<String, String> {
    val end = text.offsetByCodePoints(0, count.coerceIn(0, text.codePointCount(0, text.length)))
    return text.substring(0, end) to text.substring(end)
}
