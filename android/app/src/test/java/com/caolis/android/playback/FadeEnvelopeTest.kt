package com.caolis.android.playback

import org.junit.Assert.assertEquals
import org.junit.Test

class FadeEnvelopeTest {
    @Test fun fadesAtBothEndsAndKeepsTheMiddleAtFullVolume() {
        assertEquals(0f, FadeEnvelope.gain(0, 60_000), 0.001f)
        assertEquals(0.5f, FadeEnvelope.gain(750, 60_000), 0.001f)
        assertEquals(1f, FadeEnvelope.gain(10_000, 60_000), 0.001f)
        assertEquals(0.5f, FadeEnvelope.gain(59_250, 60_000), 0.001f)
        assertEquals(0f, FadeEnvelope.gain(60_000, 60_000), 0.001f)
    }

    @Test fun unknownDurationStillFadesIn() {
        assertEquals(0.5f, FadeEnvelope.gain(750, -1), 0.001f)
    }
}
