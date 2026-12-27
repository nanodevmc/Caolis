package com.caolis.android.cleanup

import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.Duration
import java.time.ZonedDateTime

class TemporaryCleanupTest {
    @Test fun schedulesLocalNoonAndCatchesUp() {
        val morning = ZonedDateTime.parse("2026-12-19T09:00:00+03:00")
        assertEquals(Duration.ofHours(3).toMillis(), CleanupSchedule.delayMillis(morning, "2026-12-18"))
        assertEquals(0L, CleanupSchedule.delayMillis(morning, null))
        assertEquals(0L, CleanupSchedule.delayMillis(morning.plusHours(4), "2026-12-18"))
        assertEquals(Duration.ofHours(27).toMillis(), CleanupSchedule.delayMillis(morning, "2026-12-19"))
    }
}
