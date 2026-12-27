package com.caolis.android.playback

import org.junit.Assert.assertEquals
import org.junit.Test

class AudioPrefetchTest {
    @Test fun rollingWindowUsesPlaybackOrder() {
        val order = listOf(2, 4, 1, 0, 3)
        fun next(index: Int) = order.getOrNull(order.indexOf(index) + 1) ?: -1
        assertEquals(listOf(4, 1, 0), upcomingIndices(2, 5, PREFETCH_TRACK_COUNT, ::next))
        assertEquals(listOf(1, 0, 3), upcomingIndices(4, 5, PREFETCH_TRACK_COUNT, ::next))
        assertEquals(emptyList<Int>(), upcomingIndices(3, 5, PREFETCH_TRACK_COUNT, ::next))
    }

    @Test fun repeatDoesNotRevisitCurrent() {
        assertEquals(listOf(0, 1), upcomingIndices(2, 3, 3) { (it + 1) % 3 })
        assertEquals(emptyList<Int>(), upcomingIndices(0, 1, 3) { 0 })
    }
}
