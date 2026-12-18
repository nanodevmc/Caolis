package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test

class MonthlyHistoryTest {
    @Test fun groupsPlaysByMonth() {
        val months = ListeningHistory.summarizeMonths(
            mapOf("2026-01" to mapOf("a" to 2, "b" to 1), "2026-02" to mapOf("a" to 1)),
            mapOf("a" to TrackCredit("Artist", language = "ru"), "b" to TrackCredit("Other", language = "en")),
        )
        assertEquals("2026-02", months[0].month)
        assertEquals(3, months[1].plays)
        assertEquals(2, months[1].tracks)
        assertEquals(2, months[1].artists["artist"])
        assertEquals(1, months[1].languages["en"])
    }
}
