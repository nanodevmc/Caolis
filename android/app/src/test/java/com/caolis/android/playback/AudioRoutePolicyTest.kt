package com.caolis.android.playback

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class AudioRoutePolicyTest {
    @Test fun newlyConnectedHeadsetWinsAndDisconnectFallsBack() {
        val speaker = AudioRoutePolicy.Route(1, false)
        val first = AudioRoutePolicy.Route(2, true)
        val second = AudioRoutePolicy.Route(3, true)
        val input = AudioRoutePolicy.Route(4, true, sink = false)
        assertEquals(3, AudioRoutePolicy.chooseId(listOf(speaker, first, second), listOf(second), 2))
        assertEquals(2, AudioRoutePolicy.chooseId(listOf(speaker, first), listOf(input), 3))
        assertNull(AudioRoutePolicy.chooseId(listOf(speaker), listOf(input), null))
    }
}
