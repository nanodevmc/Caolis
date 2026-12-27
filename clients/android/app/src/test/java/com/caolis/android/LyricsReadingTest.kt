package com.caolis.android

import org.junit.Assert.assertEquals
import org.junit.Test

class LyricsReadingTest {
    @Test fun parsesMultipleTimestampsAndFractions() {
        assertEquals(
            listOf(1500L to "hello", 2030L to "world", 62000L to "hello"),
            parseTimedLyrics("[01:02][00:01.5] hello\n[00:02:03] world"),
        )
    }

    @Test fun activeLineUsesTheLatestTimestamp() {
        val lines = listOf(1000L to "one", 2000L to "two", 2000L to "three", 4000L to "four")
        assertEquals(-1, lyricActiveIndex(lines, -1))
        assertEquals(-1, lyricActiveIndex(lines, 999))
        assertEquals(0, lyricActiveIndex(lines, 1000))
        assertEquals(2, lyricActiveIndex(lines, 2000))
        assertEquals(3, lyricActiveIndex(lines, 9000))
    }

    @Test fun revealKeepsUnicodeCharactersIntact() {
        val text = "При🙂вет"
        assertEquals(4, lyricRevealCount(text, .5f))
        assertEquals("При🙂" to "вет", lyricTextPrefix(text, 4))
        assertEquals("" to text, lyricTextPrefix(text, -1))
        assertEquals(text to "", lyricTextPrefix(text, 100))
    }
}
